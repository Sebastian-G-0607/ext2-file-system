package structures

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
)

// bloque de archivos que contiene el contenido de un archivo
type Fileblock struct {
	B_content [64]byte
}

func (fb *Fileblock) Print() {
	fmt.Printf("%s", fb.B_content[:])
}

func (fb *Fileblock) ReadFromFile(path string, offset int64) error {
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
		return fmt.Errorf("invalid fileblock size: %d", fbSize)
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

func (fb *Fileblock) WriteToFile(path string, offset int64) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0644)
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

	return nil
}

func (fb *Fileblock) GenDot(i int32) string {
	// Dividir el contenido en 4 líneas de 16 bytes
	line1 := string(bytes.TrimRight(fb.B_content[0:16], "\x00"))
	line2 := string(bytes.TrimRight(fb.B_content[16:32], "\x00"))
	line3 := string(bytes.TrimRight(fb.B_content[32:48], "\x00"))
	line4 := string(bytes.TrimRight(fb.B_content[48:64], "\x00"))

	// Construir las filas solo si tienen contenido
	var rows string
	if line1 != "" {
		rows += line1 + "<BR/>"
	}
	if line2 != "" {
		rows += line2 + "<BR/>"
	}
	if line3 != "" {
		rows += line3 + "<BR/>"
	}
	if line4 != "" {
		rows += line4
	}

	dotContent := fmt.Sprintf(`
		block%d [label=<
		<TABLE BORDER="1" CELLBORDER="1" CELLSPACING="0" BGCOLOR="#f9e79f">
			<TR><TD><B>File block %d</B></TD></TR>
			<TR>
				<TD ALIGN="LEFT">
					%s
				</TD>
			</TR>
		</TABLE>
	>];`, i, i, rows)

	return dotContent
}