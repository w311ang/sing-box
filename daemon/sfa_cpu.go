//go:build android && arm64 && sfa_cpu_log

package daemon

import (
	"runtime"

	"github.com/sagernet/sing/common/logger"
)

func logSFAFeatures(l logger.Logger) {
	aes, pmull := runtime.SFAARM64Features()
	l.Info("SFA CPU arm64: AES=", aes, " PMULL=", pmull, " Go=", runtime.Version())
}
