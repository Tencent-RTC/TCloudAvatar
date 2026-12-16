/* eslint-disable no-console */
/**
 * Regression smoke test: the WebSocket upgrade must be sent on a fresh
 * connection, never on a keep-alive socket that previously carried the
 * create-task POST.
 *
 * The fake server mimics the real L7 gateway: a connection that has already
 * served an HTTP request stays pinned to the HTTP handler, so an upgrade sent
 * on it gets `200 {"Response":{"Error":{"Code":"UnsupportedOperation",...}}}`
 * instead of `101`. HTTP and WS share one port, exactly like the production
 * domain. Not part of the published package.
 */
import * as http from 'http';
import type { Socket } from 'net';
import { WebSocketServer } from 'ws';
import { Client, EventType, State } from '../src';

const HTTP_LAYER_BODY = JSON.stringify({
  Response: { Error: { Code: 'UnsupportedOperation', Message: 'http method unsupported' }, RequestId: '' },
});

async function main(): Promise<void> {
  const pinnedToHttp = new WeakSet<Socket>();

  const server = http.createServer((req, res) => {
    pinnedToHttp.add(req.socket);
    let body = '';
    req.on('data', (c) => (body += c));
    req.on('end', () => {
      const reqBody = JSON.parse(body);
      res.setHeader('Content-Type', 'application/json');
      res.end(
        JSON.stringify({
          Response: { RequestId: reqBody.RequestId, TaskId: 'task_fresh', Status: 'connecting', WsSess: 'sess_fresh', Detail: '' },
        }),
      );
    });
  });

  let pinnedUpgrades = 0;
  let upgradeAttempts = 0;
  const wss = new WebSocketServer({ noServer: true });
  server.on('upgrade', (req, socket: Socket, head) => {
    upgradeAttempts++;
    // The real gateway also answers a *fresh* connection with the HTTP handler at random.
    // The first upgrade is therefore always misrouted; start() must retry on a new connection.
    const flaky = upgradeAttempts === 1;
    if (pinnedToHttp.has(socket) || flaky) {
      if (!flaky) pinnedUpgrades++;
      socket.end(
        `HTTP/1.1 200 OK\r\nContent-Type: application/json; charset=utf-8\r\nContent-Length: ${Buffer.byteLength(HTTP_LAYER_BODY)}\r\nConnection: keep-alive\r\n\r\n${HTTP_LAYER_BODY}`,
      );
      return;
    }
    wss.handleUpgrade(req, socket, head, (ws) => {
      const connid = new URL(req.url ?? '', 'http://x').searchParams.get('connid');
      ws.on('message', (data: Buffer, isBinary: boolean) => {
        if (isBinary) return;
        const env = JSON.parse(data.toString('utf8'));
        if (env.Type === 5) {
          ws.send(JSON.stringify({ ConnId: connid, SeqId: env.SeqId, Type: 6, TaskId: env.TaskId, Payload: { RequestId: env.Payload.RequestId, Status: 'on_live' } }));
        } else if (env.Type === 31) {
          ws.send(JSON.stringify({ ConnId: connid, SeqId: env.SeqId, Type: 32, TaskId: env.TaskId, Payload: { RequestId: env.Payload.RequestId, Status: 'ending' } }));
          setTimeout(() => ws.close(1000, 'closed by business'), 50);
        }
      });
    });
  });

  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  const port = (server.address() as { port: number }).port;

  // A keep-alive agent for the create POST, exactly like the default sharedHttpAgent()
  // (plain http here because the fake server has no TLS).
  const keepAlive = new http.Agent({ keepAlive: true, maxSockets: 32 });
  const client = Client.create({ sdkAppId: 1400000000, secretKey: 'test-secret-key' });
  const cfg = (client as unknown as { cfg: { consoleBaseUrl: string; wsBaseUrl: string; httpAgent: unknown } }).cfg;
  cfg.consoleBaseUrl = `http://127.0.0.1:${port}/`;
  cfg.wsBaseUrl = `ws://127.0.0.1:${port}/ws-conn/`;
  cfg.httpAgent = keepAlive;

  const session = await client.createAvatarSession({ userId: 'user_001', avatar: { persona: 'p', resourceId: 'r' } });
  const states: string[] = [];
  session.on(EventType.StateChanged, (e) => states.push(State[e.state as number]));

  try {
    await session.start();
    console.log('[smoke3] start() resolved on a fresh connection');
    await session.close();
  } finally {
    keepAlive.destroy();
    wss.close();
    server.close();
  }

  if (pinnedUpgrades > 0) {
    throw new Error(`smoke3 FAILED: ${pinnedUpgrades} upgrade(s) were sent on a pooled HTTP socket`);
  }
  if (!states.includes('Live')) {
    throw new Error(`smoke3 FAILED: never reached Live: ${states.join(',')}`);
  }
  if (upgradeAttempts !== 2) {
    throw new Error(`smoke3 FAILED: want exactly 2 upgrade attempts (1 misrouted + 1 retry), got ${upgradeAttempts}`);
  }
  console.log('[smoke3] PASSED');
}

const safetyTimer = setTimeout(() => {
  console.error('[smoke3] FAILED: timed out');
  process.exit(1);
}, 15_000);

main()
  .catch((err) => {
    console.error('[smoke3] FAILED', err);
    process.exitCode = 1;
  })
  .finally(() => clearTimeout(safetyTimer));
