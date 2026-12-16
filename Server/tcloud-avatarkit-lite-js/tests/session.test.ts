/**
 * Session-level regression tests for the fixes ported over from the Go SDK's
 * review (concurrent close()/start(), wsx inbound size limit, Create Status
 * validation). Uses the same fake-HTTP + fake-WS harness as `scripts/smoke.ts`,
 * run through `node:test` so it's part of `npm test` rather than a manual script.
 */
import assert from 'node:assert/strict';
import * as http from 'http';
import { test } from 'node:test';
import { AddressInfo } from 'net';
import { WebSocketServer, type WebSocket as WSClient } from 'ws';
import { Client, Code, EventType, State, type Session } from '../src';

interface DeleteCtx {
  ws: WSClient;
  connId: string;
  env: { SeqId: number; TaskId: string; Payload: { RequestId: string } };
}

interface Fakes {
  wss: WebSocketServer;
  wsPort: number;
  httpServer: http.Server;
  httpPort: number;
  conns: WSClient[];
  close(): Promise<void>;
}

/** startFakes spins up a fake create-HTTP endpoint + fake WS signalling server. `onDelete` lets a test control Type=32 ack timing instead of the default auto-ack. */
function startFakes(opts: {
  createStatus?: string;
  onDelete?: (ctx: DeleteCtx) => void;
} = {}): Promise<Fakes> {
  return new Promise((resolve) => {
    const httpServer = http.createServer((req, res) => {
      let body = '';
      req.on('data', (c) => (body += c));
      req.on('end', () => {
        const reqBody = JSON.parse(body);
        res.setHeader('Content-Type', 'application/json');
        res.end(
          JSON.stringify({
            Response: {
              RequestId: reqBody.RequestId,
              TaskId: 'task_abc123',
              Status: opts.createStatus ?? 'connecting',
              WsSess: 'sess_xyz789',
              Detail: '',
            },
          }),
        );
      });
    });
    httpServer.listen(0, '127.0.0.1', () => {
      const httpPort = (httpServer.address() as AddressInfo).port;

      const wss = new WebSocketServer({ port: 0, maxPayload: 4 * 1024 * 1024 });
      const conns: WSClient[] = [];
      wss.once('listening', () => {
        const wsPort = (wss.address() as AddressInfo).port;
        wss.on('connection', (ws: WSClient, req) => {
          conns.push(ws);
          const url = new URL(req.url ?? '', 'http://x');
          const connId = url.searchParams.get('connid') ?? '0';
          ws.on('message', (data: Buffer, isBinary: boolean) => {
            if (isBinary) return;
            const env = JSON.parse(data.toString('utf8'));
            if (env.Type === 5) {
              ws.send(
                JSON.stringify({
                  ConnId: connId,
                  SeqId: env.SeqId,
                  Type: 6,
                  TaskId: env.TaskId,
                  Payload: { RequestId: env.Payload.RequestId, Status: 'on_live', ExpireTime: 0 },
                }),
              );
            } else if (env.Type === 31) {
              if (opts.onDelete) {
                opts.onDelete({ ws, connId, env });
              } else {
                ws.send(
                  JSON.stringify({
                    ConnId: connId,
                    SeqId: env.SeqId,
                    Type: 32,
                    TaskId: env.TaskId,
                    Payload: { RequestId: env.Payload.RequestId, Status: 'ending' },
                  }),
                );
                setTimeout(() => ws.close(1000, 'closed by business'), 20);
              }
            }
          });
        });
        resolve({
          wss,
          wsPort,
          httpServer,
          httpPort,
          conns,
          close: () =>
            new Promise((r) => {
              wss.close(() => httpServer.close(() => r()));
            }),
        });
      });
    });
  });
}

function pointAtFakes(client: Client, f: Fakes): void {
  const cfg = (client as unknown as { cfg: { consoleBaseUrl: string; wsBaseUrl: string; httpAgent: unknown } }).cfg;
  cfg.consoleBaseUrl = `http://127.0.0.1:${f.httpPort}/`;
  cfg.wsBaseUrl = `ws://127.0.0.1:${f.wsPort}/`;
  cfg.httpAgent = undefined;
}

async function makeSession(f: Fakes): Promise<Session> {
  const client = Client.create({ sdkAppId: 1400000000, secretKey: 'test-secret-key' });
  pointAtFakes(client, f);
  return client.createAvatarSession({ userId: 'user_001', avatar: { persona: 'p', resourceId: 'r' } });
}

/** trackStates registers a StateChanged handler and returns the list of state names seen so far (live-updated). */
function trackStates(session: Session): string[] {
  const states: string[] = [];
  session.on(EventType.StateChanged, (e) => states.push(State[e.state as number]));
  return states;
}

/**
 * waitFor polls `cond` until it's true or `timeoutMs` elapses. Used instead of a
 * fixed `setTimeout` wait so tests fail fast with a clear message rather than
 * silently hanging until the outer `node --test` runner's own timeout (which,
 * unlike an assertion failure, produces no useful diagnostic).
 */
async function waitFor(cond: () => boolean, timeoutMs: number, msg: string): Promise<void> {
  const start = Date.now();
  while (!cond()) {
    if (Date.now() - start > timeoutMs) throw new Error(`waitFor timed out: ${msg}`);
    await new Promise((r) => setTimeout(r, 10));
  }
}

test('close(): 并发调用，第二个必须等第一个把会话推进到终态才返回', async () => {
  let delCtx: DeleteCtx | undefined;
  const f = await startFakes({
    onDelete: (ctx) => {
      delCtx = ctx; // 故意不回 Type=32：留出窗口验证并发 close() 的等待语义。
    },
  });
  try {
    const session = await makeSession(f);
    await session.start();
    const states = trackStates(session);

    const first = session.close();
    // 第一个 close() 还卡在等 Type=32 时，立刻发第二个。
    const second = session.close();

    let secondResolved = false;
    void second.then(() => (secondResolved = true));
    await new Promise((r) => setTimeout(r, 100));
    assert.equal(secondResolved, false, '第二个 close() 不应在会话未终结前提前返回');
    assert.ok(!states.includes('Ended'), '此时会话不应已终结');

    assert.ok(delCtx, '服务端应已收到 Type=31');
    const { ws, connId, env } = delCtx!;
    ws.send(
      JSON.stringify({
        ConnId: connId,
        SeqId: env.SeqId,
        Type: 32,
        TaskId: env.TaskId,
        Payload: { RequestId: env.Payload.RequestId, Status: 'ending' },
      }),
    );
    ws.close(1000, 'closed by business');

    await first;
    await second;
    assert.ok(states.includes('Ended'), `应已终结，实际: ${states.join(',')}`);
  } finally {
    await f.close();
  }
});

test('close(): 从 State.Ending 发起的并发 close() 也必须等终态，而不是立即返回', async () => {
  let delCtx: DeleteCtx | undefined;
  const f = await startFakes({ onDelete: (ctx) => (delCtx = ctx) });
  try {
    const session = await makeSession(f);
    await session.start();
    const states = trackStates(session);

    const first = session.close();
    // 等第一个 close() 真正发出 Type=31 之后再发第二个，确保是从同一时刻切片测的是
    // "另一个 close 已在途" 这条路径，而不是两个几乎同时的调用。
    await new Promise((r) => setTimeout(r, 50));
    assert.ok(delCtx, '服务端应已收到 Type=31');

    const second = session.close();
    let secondResolved = false;
    void second.then(() => (secondResolved = true));
    await new Promise((r) => setTimeout(r, 50));
    assert.equal(secondResolved, false, '第二个 close() 不应提前返回');

    const { ws, connId, env } = delCtx!;
    ws.send(
      JSON.stringify({
        ConnId: connId,
        SeqId: env.SeqId,
        Type: 32,
        TaskId: env.TaskId,
        Payload: { RequestId: env.Payload.RequestId, Status: 'ending' },
      }),
    );
    ws.close(1000, 'closed by business');

    await first;
    await second;
    assert.ok(states.includes('Ended'), `应已终结，实际: ${states.join(',')}`);
  } finally {
    await f.close();
  }
});

test('start(): 并发调用返回 Code.Starting（非 Code.NotLive），且只建一次连接', async () => {
  const f = await startFakes();
  try {
    const client = Client.create({ sdkAppId: 1400000000, secretKey: 'test-secret-key' });
    pointAtFakes(client, f);
    const session = await client.createAvatarSession({ userId: 'user_001', avatar: { persona: 'p', resourceId: 'r' } });

    const [r1, r2] = await Promise.allSettled([session.start(), session.start()]);
    const results = [r1, r2];
    const fulfilled = results.filter((r) => r.status === 'fulfilled');
    const rejected = results.filter((r) => r.status === 'rejected') as PromiseRejectedResult[];
    assert.equal(fulfilled.length, 1, '恰好一个并发 start() 成功');
    assert.equal(rejected.length, 1);
    assert.equal(rejected[0].reason.code, Code.Starting, '另一个必须是 Code.Starting，而不是 Code.NotLive');
    assert.equal(f.conns.length, 1, '并发 start() 不得重复建连');
    await session.close();
  } finally {
    await f.close();
  }
});

test('createTask: Status 既非 connecting 也非 on_live 时在 create 阶段直接报错', async () => {
  const f = await startFakes({ createStatus: 'ended' });
  try {
    const client = Client.create({ sdkAppId: 1400000000, secretKey: 'test-secret-key' });
    pointAtFakes(client, f);
    await assert.rejects(
      client.createAvatarSession({ userId: 'user_001', avatar: { persona: 'p', resourceId: 'r' } }),
      (e: { phase?: string; message?: string }) => {
        assert.equal(e.phase, 'create');
        assert.match(e.message ?? '', /ended/);
        return true;
      },
    );
  } finally {
    await f.close();
  }
});

test('wsx: 入站消息超过 1 MiB 时连接被关闭，触发重连并报 Code.FrameTooLarge', async () => {
  // 超限不等于任务终止：和协议里其它可重连的断线原因（1009/超时/网络错误）一样，
  // 这里应该走 onConnLost -> reconnect，而不是直接终结 —— 与 Go SDK 的行为一致。
  const f = await startFakes();
  try {
    const session = await makeSession(f);
    const states = trackStates(session);
    let reconnectCode: string | undefined;
    session.on(EventType.Reconnecting, (e) => {
      reconnectCode = e.err?.code;
    });
    await session.start();

    assert.equal(f.conns.length, 1);
    // 服务端主动推一条超过 1 MiB 的消息；客户端的 maxPayload 必须拒绝它。
    f.conns[0].send(Buffer.alloc(2 * 1024 * 1024, 'x'));

    await waitFor(() => reconnectCode !== undefined, 5000, 'Reconnecting 事件未触发');
    assert.equal(reconnectCode, Code.FrameTooLarge);
    // 重连后应回到 Live：第二次进入 Live 之前，中间必有一次 Starting（第一次 start() 的
    // Starting 已经在 states[0] 里，所以这里按"至少两次 Live"来判断，而不是看最后一个状态）。
    await waitFor(() => states.filter((s) => s === 'Live').length >= 2, 5000, '重连后未回到 Live');

    await session.close();
    assert.ok(states.includes('Ended'), `close 后应已终结，实际: ${states.join(',')}`);
  } finally {
    await f.close();
  }
});
