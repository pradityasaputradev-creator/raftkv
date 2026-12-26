package storage

import (
	"encoding/binary"
	"hash/crc32"
	"os"
)

// Format record: [crc 4][panjang 4][op 1][panjangKey 4][key][value]
type wal struct {
	f *os.File
}

func openWAL(path string, apply func(op byte, key, val string)) (*wal, error) {
	buf, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}
	off := 0
	for len(buf)-off >= 8 {
		sum := binary.LittleEndian.Uint32(buf[off:])
		n := int(binary.LittleEndian.Uint32(buf[off+4:]))
		if n < 5 || n > len(buf)-off-8 {
			break
		}
		p := buf[off+8 : off+8+n]
		k := int(binary.LittleEndian.Uint32(p[1:]))
		if crc32.ChecksumIEEE(p) != sum || k > n-5 {
			break
		}
		apply(p[0], string(p[5:5+k]), string(p[5+k:]))
		off += 8 + n
	}

	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	// buang record rusak di ekor file
	if err := f.Truncate(int64(off)); err != nil {
		f.Close()
		return nil, err
	}
	if _, err := f.Seek(int64(off), 0); err != nil {
		f.Close()
		return nil, err
	}
	return &wal{f: f}, nil
}

func (w *wal) append(op byte, key, val string) error {
	p := []byte{op}
	p = binary.LittleEndian.AppendUint32(p, uint32(len(key)))
	p = append(append(p, key...), val...)

	rec := binary.LittleEndian.AppendUint32(nil, crc32.ChecksumIEEE(p))
	rec = binary.LittleEndian.AppendUint32(rec, uint32(len(p)))
	rec = append(rec, p...)

	if _, err := w.f.Write(rec); err != nil {
		return err
	}
	return w.f.Sync()
}
