package main

import (
	_ "go_project/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"go_project/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
