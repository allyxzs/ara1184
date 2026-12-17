# ARA 1184 — Plan de Duelo

[English](README.md) · [Português](README.pt-BR.md) · **Español**

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo">

> Un pequeño paso por el desierto cada vez — tareas prácticas y emocionales, a tu ritmo.

## Qué hace

Un plan amable de tareas tras una pérdida: pasos prácticos, emocionales, sociales y rituales por energía y plazo. Interfaz en inglés, portugués y español — selector en la página, preferencia guardada en localStorage, inglés por defecto.

Demostración determinista sin conexión (datos ficticios, fechas de referencia fijas):

```bash
./bin/ara1184 demo
./bin/ara1184 analyze exemplo/dados.json
```

![print](assets/print.png)

![grafico](assets/grafico.svg)

## Cómo ejecutarlo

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

## Pruebas

```bash
make test   # core, server and EN/PT/ES i18n + README link checks
make check  # tests + grafico.svg byte diff + demo + example
```

## Privacidad

Local and private: binds only `127.0.0.1:11840`, no external network, no CDN, no telemetry, no account. Your entries never leave this machine; nothing is stored unless you save it yourself.

## Límites honestos

Límites honestos: esto es un apoyo privado de autorreflexión, no es terapia, diagnóstico ni consejo médico, y no sustituye a un profesional cualificado ni a un servicio de apoyo. Si alguna vez sientes que podrías hacerte daño, contacta de inmediato con emergencias locales o una persona de confianza. Nada sale de esta máquina.

## Licencia

MIT — Copyright (c) 2026 allyxzs. See [LICENSE](LICENSE).
