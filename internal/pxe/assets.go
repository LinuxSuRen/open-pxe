package pxe

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed assets/ipxe-arm64.efi assets/ipxe-x86_64.efi assets/undionly.kpxe
var bootAssets embed.FS

const (
	bootFileARM64  = "ipxe-arm64.efi"
	bootFileX86_64 = "ipxe-x86_64.efi"
	bootFileBIOS   = "undionly.kpxe"
)

func readBootAsset(name string) ([]byte, error) {
	data, err := fs.ReadFile(bootAssets, "assets/"+name)
	if err != nil {
		return nil, fmt.Errorf("引导文件 %s 缺失: %w", name, err)
	}
	return data, nil
}

func BootFiles() []string {
	return []string{bootFileARM64, bootFileX86_64, bootFileBIOS}
}
