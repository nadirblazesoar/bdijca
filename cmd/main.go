// 📡 Trading signals: https://194-242-56-10.sslip.io/m/gh
package main

import (
	"github.com/trustwallet/assets/internal/manager"
)

func main() {
	manager.InitCommands()
	manager.Execute()
}
