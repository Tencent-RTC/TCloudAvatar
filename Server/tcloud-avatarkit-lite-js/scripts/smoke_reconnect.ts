/* eslint-disable no-console */
/**
 * Local smoke test #2: exercises the reconnect path (server drops the
 * connection with a retryable close code after going live, SDK should
 * reconnect and fire Reconnecting/Reconnected) and the "close while not
 * live" degrade-to-local-close path. Not part of the published package.
 */
import * as http from 'http';
import { WebSocketServer, type WebSocket as WSClient } from 'ws';
import { Client, EventType, State } from '../src';

async function main(): Promise<void> {
  const httpServer = http.createServer((req, res) => {
    let body = '';
    req.on('data', (c) => (body += c));
    req.on('end', () => {
      const reqBody = JSON.parse(body);
      res.setHeader('Content-Type', 'application/json');
      res.end(
        JSON.stringify({
          Response: { RequestId: reqBody.RequestId, TaskId: 'task_recon', Status: 'connecting', WsSess: 'sess_recon', Detail: '' },
        }),
      );
    });
  });
  await new Promise<void>((resolve) => httpServer.listen(0, '127.0.0.1', resolve));
  const httpPort = (httpServer.address() as { port: number }).port;

  const wss = new WebSocketServer({ port: 0 });
  await new Promise((resolve) => wss.once('listening', resolve));
  const wsPort = (wss.address() as { port: number }).port;

  let connectionCount = 0;
  wss.on('connection', (ws: WSClient, req) => {
    connectionCount++;
    const isFirst = connectionCount === 1;
    const url = new URL(req.url ?? '', 'http://x');
    const connid = url.searchParams.get('connid');
    console.log(`[server] connection #${connectionCount}, connid=${connid}`);

    ws.on('message', (data: Buffer, isBinary: boolean) => {
      if (isBinary) return;
      const env = JSON.parse(data.toString('utf8'));
      if (env.Type === 5) {
        ws.send(
          JSON.stringify({
            ConnId: connid,
            SeqId: env.SeqId,
            Type: 6,
            TaskId: env.TaskId,
            Payload: { RequestId: env.Payload.RequestId, Status: 'on_live', ExpireTime: 0 },
          }),
        );
        if (isFirst) {
          // Drop the connection shortly after going live with a retryable code (1011).
          setTimeout(() => ws.close(1011, 'internal error'), 100);
        }
      } else if (env.Type === 31) {
        // Must answer Delete, otherwise close() waits the full 10s DELETE_TIMEOUT.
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

  const client = Client.create({ sdkAppId: 1400000000, secretKey: 'test-secret-key' });
  const cfg = (client as unknown as { cfg: { consoleBaseUrl: string; wsBaseUrl: string; httpAgent: unknown } }).cfg;
  cfg.consoleBaseUrl = `http://127.0.0.1:${httpPort}/`;
  cfg.wsBaseUrl = `ws://127.0.0.1:${wsPort}/`;
  cfg.httpAgent = undefined;

  const session = await client.createAvatarSession({ userId: 'user_001', avatar: { persona: 'p', resourceId: 'r' } });

  const events: string[] = [];
  session.on(EventType.StateChanged, (e) => events.push(`state:${State[e.state as number]}`));
  session.on(EventType.Reconnecting, () => events.push('reconnecting'));
  session.on(EventType.Reconnected, () => events.push('reconnected'));

  await session.start();
  console.log('[smoke2] start() resolved');

  // Wait long enough for the drop + reconnect cycle to complete.
  await new Promise((r) => setTimeout(r, 1500));
  console.log('[smoke2] events:', events);

  if (!events.includes('reconnecting') || !events.includes('reconnected')) {
    throw new Error(`smoke2 FAILED: reconnect cycle not observed: ${events.join(',')}`);
  }
  if (connectionCount < 2) {
    throw new Error(`smoke2 FAILED: expected >=2 connections, got ${connectionCount}`);
  }

  await session.close();
  console.log('[smoke2] closed, final events:', events);

  // ---- second session: close() while never started (Idle -> local close) ----
  const session2 = await client.createAvatarSession({ userId: 'user_002', avatar: { persona: 'p', resourceId: 'r' } });
  const events2: string[] = [];
  session2.on(EventType.StateChanged, (e) => events2.push(`state:${State[e.state as number]}`));
  await session2.close();
  console.log('[smoke2] idle-close events:', events2);
  if (!events2.includes('state:Ended')) {
    throw new Error(`smoke2 FAILED: idle close did not reach Ended: ${events2.join(',')}`);
  }

  wss.close();
  httpServer.close();
  console.log('[smoke2] PASSED');
}

const safetyTimer = setTimeout(() => {
  console.error('[smoke2] FAILED: timed out');
  process.exit(1);
}, 8_000);

main()
  .catch((err) => {
    console.error('[smoke2] FAILED', err);
    process.exitCode = 1;
  })
  .finally(() => clearTimeout(safetyTimer));
