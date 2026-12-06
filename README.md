# go-logger

![](docs/banner.avif)

[![CI](https://github.com/tupinumboor/go-logger/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/tupinumboor/go-logger/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/tupinumboor/go-logger)](https://github.com/tupinumboor/go-logger/releases)
[![MIT](https://img.shields.io/github/license/tupinumboor/go-logger)](LICENSE)

Минималистичный логгер для Go. Пишет в `stderr` с меткой уровня и временем UTC.

```sh
go get github.com/tupinumboor/go-logger
```

```go
package main

import "github.com/tupinumboor/go-logger"

func main() {
	logger.Info("Service started")
	logger.Success("Payment %s received", "123")
}
```

Уровни `DEBUG`, `INFO`, `WARN`, `ERROR` и `SUCCESS`. Чтобы включить `DEBUG`, запусти приложение с `DEBUG_LOGS=true`.
