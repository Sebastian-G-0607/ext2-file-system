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

func (inode *Inode) GenDot(i int32, absPath string, sb *SuperBlock) string {
	// obtener tiempos legibles
	atimeStr := time.Unix(int64(inode.I_atime), 0).Format("2006-01-02 15:04:05")
	
	dotContent := fmt.Sprintf(`
		inode%d [label=<
		<TABLE BORDER="1" CELLBORDER="1" CELLSPACING="0" BGCOLOR="#9fd3f6">
			<TR><TD COLSPAN="2"><B>inode %d</B></TD></TR>
			<TR><TD>i_uid</TD><TD>%d</TD></TR>
			<TR><TD>i_size</TD><TD>%d</TD></TR>
			<TR><TD>i_atime</TD><TD>%s</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap0">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap1">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap2">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap3">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap4">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap5">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap6">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap7">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap8">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap9">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap10">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap11">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap12">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap13">%d</TD></TR>
			<TR><TD>i_block_%d</TD><TD PORT="ap14">%d</TD></TR>
		</TABLE>>];`, 
		 i, i, inode.I_uid, inode.I_s, atimeStr,
		 0, inode.I_block[0],
		 1, inode.I_block[1],
		 2, inode.I_block[2],
		 3, inode.I_block[3],
		 4, inode.I_block[4],
		 5, inode.I_block[5],
		 6, inode.I_block[6],
		 7, inode.I_block[7],
		 8, inode.I_block[8],
		 9, inode.I_block[9],
		 10, inode.I_block[10],
		 11, inode.I_block[11],
		 12, inode.I_block[12],
		 13, inode.I_block[13],
		 14, inode.I_block[14],
	)

	for j := 0; j < 12; j++ {
		if inode.I_block[j] != -1 {
			dotContent += fmt.Sprintf("inode%d:ap%d -> block%d;\n", i, j, inode.I_block[j])
		}
	}
	for k := 0; k < 12; k++ {
		if inode.I_block[k] == -1 {
			continue
		}
		if inode.I_type[0] == '0' { // carpeta
			// obtener el bloque de carpeta
			block := &Folderblock{}
			block.ReadFromFile(absPath, int64(sb.S_block_start+sb.S_block_s*inode.I_block[k]))
			dotContent += block.GenDot(inode.I_block[k], absPath, sb)
		} else if inode.I_type[0] == '1' { // archivo
			// obtener el bloque de archivo
			block := &Fileblock{}
			block.ReadFromFile(absPath, int64(sb.S_block_start+sb.S_block_s*inode.I_block[k]))
			dotContent += block.GenDot(inode.I_block[k])
		}
	}
	return dotContent
}