package shared

import (
	"strings"

	"github.com/xmhrnx/remanance/locales"
)

func Join(parts []string) string { return strings.Join(parts, locales.T("common.separator")) }
