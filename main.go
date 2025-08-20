package main

import (
	_ "smartledger-api/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"smartledger-api/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
