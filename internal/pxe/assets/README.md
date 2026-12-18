# iPXE boot binaries

These binaries are unmodified builds downloaded from <https://boot.ipxe.org>:

- `ipxe-arm64.efi` — arm64 UEFI build (`arm64-efi/ipxe.efi`)
- `ipxe-x86_64.efi` — x86_64 UEFI build (`x86_64-efi/ipxe.efi`)
- `undionly.kpxe` — legacy BIOS build

iPXE is licensed under GPL-2.0. Source code: <https://github.com/ipxe/ipxe>.
They are embedded into the OpenPXE binary and served over TFTP for PXE chainloading.
