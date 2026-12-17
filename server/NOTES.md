## Debug `redis-cli` and `server` interactions

```bash
socat -v TCP4-LISTEN:7024 TCP4:127.0.0.1:7023
```

This creates a local port forwarder that writes messages to stdout.
