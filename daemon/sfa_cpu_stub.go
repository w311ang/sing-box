//go:build !android || !arm64 || !sfa_cpu_log

package daemon

import "github.com/sagernet/sing/common/logger"

func logSFAFeatures(logger.Logger) {}
