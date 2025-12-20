package structures

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"time"
)

type Inode struct {
	I_uid   int32		// user id
	I_gid   int32		// group id
	I_s     int32		// size in bytes
	I_atime float32		// last access time
	I_ctime float32		// creation time
	I_mtime float32		// last modification time
	I_block [15]int32	// pointers to blocks
	I_type  [1]byte		// '0' carpeta, '1' archivo
	I_perm  [3]byte		// permisos rwx
}

// escribir en archivo con offset
func (inode *Inode) ReadFromFile(path string, offset int64) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Seek(offset, 0)
	if err != nil {
		return err
	}

	inodeSize := binary.Size(inode)
	if inodeSize <= 0 {
		return fmt.Errorf("invalid Inode size: %d", inodeSize)
	}

	buffer := make([]byte, inodeSize)
	_, err = file.Read(buffer)
	if err != nil {
		return err
	}

	reader := bytes.NewReader(buffer)
	err = binary.Read(reader, binary.LittleEndian, inode)
	if err != nil {
		return err
	}

	return nil
}

func (inode *Inode) WriteToFile(path string, offset int64) error {
	file, err := os.OpenFile(path,os.O_RDWR|os.O_CREATE|os.O_SYNC,0644,)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Seek(offset, 0)
	if err != nil {
		return err
	}

	err = binary.Write(file, binary.LittleEndian, inode)
	if err != nil {
		return err
	}

	return nil
}

func (inode *Inode) LastUsedBlock() (int, int, error) {
	for i := 0; i <= 12; i++ {
		if inode.I_block[i] == -1 {
			return int(inode.I_block[i-1]), i - 1, nil
		}
	}
	return -1, -1, fmt.Errorf("no free blocks available")
}

func (inode *Inode) Print() {
	atime := time.Unix(int64(inode.I_atime), 0)
	ctime := time.Unix(int64(inode.I_ctime), 0)
	mtime := time.Unix(int64(inode.I_mtime), 0)

	fmt.Printf("I_uid: %d\n", inode.I_uid)
	fmt.Printf("I_gid: %d\n", inode.I_gid)
	fmt.Printf("I_size: %d\n", inode.I_s)
	fmt.Printf("I_atime: %s\n", atime.Format(time.RFC3339))
	fmt.Printf("I_ctime: %s\n", ctime.Format(time.RFC3339))
	fmt.Printf("I_mtime: %s\n", mtime.Format(time.RFC3339))
	fmt.Printf("I_block: %v\n", inode.I_block)
	fmt.Printf("I_type: %s\n", string(inode.I_type[:]))
	fmt.Printf("I_perm: %s\n", string(inode.I_perm[:]))
}
