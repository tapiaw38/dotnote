//go:build android

package mobile

import "dotnote/internal/adapters/integrations/lookupdial"

func prepareNetwork() {
	lookupdial.InstallDefault()
}
