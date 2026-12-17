# ARA 1184 — Grief Plan

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> One small step across the desert at a time — practical and emotional tasks, at your pace.

## What it does

A gentle task plan after a loss: practical, emotional, social and ritual steps sorted by energy and due day. Interface in English, Portuguese and Spanish — selector in the page, preference saved in localStorage, English by default.

Deterministic offline demo (fictional data, fixed reference dates):

```bash
./bin/ara1184 demo
./bin/ara1184 analyze exemplo/dados.json
```

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Run it

```bash
./bin/ara1184 serve   # http://127.0.0.1:11840
./bin/ara1184 --version
make check
```

Language: Go (standard library only, zero dependencies). Layout: wide desert-horizon banner, task cards in a horizontal trail; palette accent `#fb923c` on a dark premium dashboard.

## Local API

- `GET /api/health` → `{"ok":true,"agente":"ara1184","porta":11840}`
- `GET /api/demo`
- `POST /api/analyze` with JSON like `{"tasks":[{"title":"Call a friend","area":"social","due_in_days":1,"energy":1,"done":false}]}`

## Tests

```bash
make test   # core, server and EN/PT/ES i18n + README link checks
make check  # tests + grafico.svg byte diff + demo + example
```

## Privacy

Local and private: binds only `127.0.0.1:11840`, no external network, no CDN, no telemetry, no account. Your entries never leave this machine; nothing is stored unless you save it yourself.

## Honest limits

Honest limits: this is a private self-reflection aid, not therapy, diagnosis or medical advice, and it does not replace a qualified professional or support service. If you ever feel you might harm yourself, please contact local emergency services or a trusted person right away. Nothing leaves this machine.

## License

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
