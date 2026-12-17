# ARA 1184 — Plano de Luto

[English](README.md) · **Português** · [Español](README.es.md)

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Um pequeno passo pelo deserto de cada vez — tarefas práticas e emocionais, no seu ritmo.

## O que faz

Um plano gentil de tarefas após uma perda: passos práticos, emocionais, sociais e rituais por energia e prazo. Interface em inglês, português e espanhol — seletor na página, preferência salva em localStorage, inglês padrão.

Demonstração determinística offline (dados fictícios, datas de referência fixas):

```bash
./bin/ara1184 demo
./bin/ara1184 analyze exemplo/dados.json
```

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1184 serve   # http://127.0.0.1:11840
./bin/ara1184 --version
make check
```

Language: Go (standard library only, zero dependencies). Layout: wide desert-horizon banner, task cards in a horizontal trail; palette accent `#fb923c` on a dark premium dashboard.

## API local

- `GET /api/health` → `{"ok":true,"agente":"ara1184","porta":11840}`
- `GET /api/demo`
- `POST /api/analyze` with JSON like `{"tasks":[{"title":"Call a friend","area":"social","due_in_days":1,"energy":1,"done":false}]}`

## Testes

```bash
make test   # core, server and EN/PT/ES i18n + README link checks
make check  # tests + grafico.svg byte diff + demo + example
```

## Privacidade

Local and private: binds only `127.0.0.1:11840`, no external network, no CDN, no telemetry, no account. Your entries never leave this machine; nothing is stored unless you save it yourself.

## Limites honestos

Limites honestos: isto é um apoio privado de autorreflexão, não é terapia, diagnóstico nem orientação médica, e não substitui profissional qualificado ou serviço de apoio. Se algum dia sentir que pode se machucar, procure imediatamente o serviço de emergência local ou uma pessoa de confiança. Nada sai desta máquina.

## Licença

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
