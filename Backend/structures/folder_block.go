package structures

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
)

type Folderblock struct {
	B_content [4]Foldercontent
}

type Foldercontent struct {
	B_name  [12]byte
	B_inodo int32
}

func (fb *Folderblock) ReadFromFile(path string, offset int64) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Seek(offset, 0)
	if err != nil {
		return err
	}

	fbSize := binary.Size(fb)
	if fbSize <= 0 {
		return fmt.Errorf("invalid FolderBlock size: %d", fbSize)
	}

	buffer := make([]byte, fbSize)
	_, err = file.Read(buffer)
	if err != nil {
		return err
	}

	reader := bytes.NewReader(buffer)
	err = binary.Read(reader, binary.LittleEndian, fb)
	if err != nil {
		return err
	}

	return nil
}

func (fb *Folderblock) Print() {
	fmt.Println("Folder Block:")
	for i, content := range fb.B_content {
		name := string(bytes.TrimRight(content.B_name[:], "\x00"))
		fmt.Printf("  Content %d: Name='%s', Inode=%d\n", i, name, content.B_inodo)
	}
}

func (fb *Folderblock) WriteToFile(path string, offset int64) error {
    file, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
    if err != nil {
        return err
    }
    defer file.Close()

    _, err = file.Seek(offset, 0)
    if err != nil {
        return err
    }

    err = binary.Write(file, binary.LittleEndian, fb)
    if err != nil {
        return err
    }

    // CRUCIAL: Forzar la escritura al disco
    err = file.Sync()
    if err != nil {
        return err
    }

    return nil
}
