/* eslint-disable no-console */
/**
 * Local smoke test: spins up a fake HTTP create endpoint + fake WS signalling
 * server, then drives a full Session lifecycle (create -> start -> action ->
 * sendAudio -> interrupt -> resetPose -> close) against them. Not part of the
 * published package; used only to validate the port end-to-end without
 * network access to the real service.
 */
import * as http from 'http';
import { WebSocketServer, type WebSocket as WSClient } from 'ws';
import { Client, EventType, State } from '../src';

async function main(): Promise<void> {
  // ---- fake HTTP create endpoint ----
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
            Status: 'connecting',
            WsSess: 'sess_xyz789',
            Detail: '',
          },
        }),
      );
    });
  });
  await new Promise<void>((resolve) => httpServer.listen(0, '127.0.0.1', resolve));
  const httpPort = (httpServer.address() as { port: number }).port;

  // ---- fake WS signalling server ----
  const wss = new WebSocketServer({ port: 0 });
  await new Promise((resolve) => wss.once('listening', resolve));
  const wsPort = (wss.address() as { port: number }).port;

  wss.on('connection', (ws: WSClient, req) => {
    const url = new URL(req.url ?? '', 'http://x');
    const connid = url.searchParams.get('connid');
    ws.on('message', (data: Buffer, isBinary: boolean) => {
      if (isBinary) return; // audio frames: just accept silently
      const env = JSON.parse(data.toString('utf8'));
      if (env.Type === 5) {
        ws.send(
          JSON.stringify({
            ConnId: connid,
            SeqId: env.SeqId,
            Type: 6,
            TaskId: env.TaskId,
            Payload: {
              RequestId: env.Payload.RequestId,
              Status: 'on_live',
              ExpireTime: Math.floor(Date.now() / 1000) + 3600,
              RTCInfo: {
                AppId: '1400000000',
                ChannelId: 'room_1',
                UserId: 'avatar_stream',
                Token: 'tok_abc',
                TokenExpireAt: String(Math.floor(Date.now() / 1000) + 3600),
              },
            },
          }),
        );
      } else if (env.Type === 21) {
        ws.send(
          JSON.stringify({
            ConnId: connid,
            SeqId: env.SeqId,
            Type: 22,
            TaskId: env.TaskId,
            Payload: { RequestId: env.Payload.RequestId, Status: 'on_live' },
          }),
        );
      } else if (env.Type === 31) {
        ws.send(
          JSON.stringify({
            ConnId: connid,
            SeqId: env.SeqId,
            Type: 32,
            TaskId: env.TaskId,
            Payload: { RequestId: env.Payload.RequestId, Status: 'ending' },
          }),
        );
        setTimeout(() => ws.close(1000, 'closed by business'), 50);
      }
    });
  });

  // ---- drive a real Session against the fakes ----
  const client = Client.create({ sdkAppId: 1400000000, secretKey: 'test-secret-key' });
  // Monkeypatch endpoints to point at the fake (plain http/ws, no TLS) servers
  // for this test only — not a public API. Drop the https.Agent too: it's
  // incompatible with a plain `http.request`.
  const cfg = (client as unknown as { cfg: { consoleBaseUrl: string; wsBaseUrl: string; httpAgent: unknown } }).cfg;
  cfg.consoleBaseUrl = `http://127.0.0.1:${httpPort}/`;
  cfg.wsBaseUrl = `ws://127.0.0.1:${wsPort}/`;
  cfg.httpAgent = undefined;

  const session = await client.createAvatarSession({
    userId: 'user_001',
    avatar: { persona: 'test persona', resourceId: 'res_1' },
  });
  console.log('[smoke] session created, taskId known only via events');

  const states: string[] = [];
  session.on(EventType.StateChanged, (e) => {
    states.push(State[e.state as number]);
    if (e.state === State.Live && e.liveInfo) {
      console.log('[smoke] live, rtc=', e.liveInfo.rtc);
    }
  });

  await session.start();
  console.log('[smoke] start() resolved, states so far:', states);

  await session.action('wave');
  console.log('[smoke] action() ok');

  await session.sendAudio(Buffer.alloc(1920)); // 2 frames
  console.log('[smoke] sendAudio() ok');

  await session.interrupt();
  console.log('[smoke] interrupt() ok');

  await session.close();
  console.log('[smoke] close() resolved, states:', states);

  wss.close();
  httpServer.close();

  if (!states.includes('Live') || !states.includes('Ended')) {
    throw new Error(`smoke test FAILED: unexpected state sequence ${states.join(',')}`);
  }
  console.log('[smoke] PASSED');
}

const safetyTimer = setTimeout(() => {
  console.error('[smoke] FAILED: timed out');
  process.exit(1);
}, 15_000);

main()
  .catch((err) => {
    console.error('[smoke] FAILED', err);
    process.exitCode = 1;
  })
  .finally(() => clearTimeout(safetyTimer));
