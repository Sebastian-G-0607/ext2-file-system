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

func (fb *Folderblock) GenDot(i int32, absPath string, sb *SuperBlock) string {
	dotContent := fmt.Sprintf(`
		block%d [label=<
			<TABLE BORDER="1" CELLBORDER="1" CELLSPACING="0" BGCOLOR="#f7a1a1">
				<TR><TD COLSPAN="2"><B>Folder Block %d</B></TD></TR>
				<TR><TD>%s</TD><TD PORT="c0">%d</TD></TR>
				<TR><TD>%s</TD><TD PORT="c1">%d</TD></TR>
				<TR><TD>%s</TD><TD PORT="c2">%d</TD></TR>
				<TR><TD>%s</TD><TD PORT="c3">%d</TD></TR>
			</TABLE>
		>];`,
		i, i,
		string(bytes.TrimRight(fb.B_content[0].B_name[:], "\x00")), fb.B_content[0].B_inodo,
		string(bytes.TrimRight(fb.B_content[1].B_name[:], "\x00")), fb.B_content[1].B_inodo,
		string(bytes.TrimRight(fb.B_content[2].B_name[:], "\x00")), fb.B_content[2].B_inodo,
		string(bytes.TrimRight(fb.B_content[3].B_name[:], "\x00")), fb.B_content[3].B_inodo,
	)
	for j := 0; j < 4; j++ {
		if fb.B_content[j].B_inodo != -1 {
			if string(bytes.TrimRight(fb.B_content[j].B_name[:], "\x00")) == "." || string(bytes.TrimRight(fb.B_content[j].B_name[:], "\x00")) == ".." {
				continue
			}
			// obtener el inodo
			inode := &Inode{}
			inode.ReadFromFile(absPath, int64(sb.S_inode_start + sb.S_inode_s * fb.B_content[j].B_inodo))
			dotContent += inode.GenDot(fb.B_content[j].B_inodo, absPath, sb)

			// agregar al dotContent
			dotContent += fmt.Sprintf(`
				block%d:c%d -> inode%d;`, 
				i, j, fb.B_content[j].B_inodo,
			)
		}
	}

	return dotContent
}

