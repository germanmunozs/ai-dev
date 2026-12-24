package winfs

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"os"
	"strconv"

	"golang.org/x/sys/windows"
)

// FileIdentity reports the open file's volume serial number and 128-bit
// file ID (FILE_ID_INFO) as canonical decimal strings, the Windows
// counterpart of a device and an inode (Feature 020, research-git.md
// G-01.3). A hard link shares them; a copy does not.
func FileIdentity(f *os.File) (volume, id string, err error) {
	// FILE_ID_INFO: a 64-bit volume serial number, then a 16-byte file ID.
	var info [24]byte
	if err := windows.GetFileInformationByHandleEx(windows.Handle(f.Fd()), windows.FileIdInfo, &info[0], uint32(len(info))); err != nil {
		return "", "", fmt.Errorf("identify %s: %w", f.Name(), err)
	}
	serial := binary.LittleEndian.Uint64(info[:8])
	// FILE_ID_128 is stored least significant byte first.
	var bigEndian [16]byte
	for i := range bigEndian {
		bigEndian[i] = info[23-i]
	}
	return strconv.FormatUint(serial, 10), new(big.Int).SetBytes(bigEndian[:]).String(), nil
}
