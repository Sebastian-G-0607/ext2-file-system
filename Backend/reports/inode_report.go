package reports

import (
	structures "Backend/structures"
	utils "Backend/utils"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func ReportInode(mbr *structures.MBR, sb *structures.SuperBlock, diskname string, name string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	absPathOfDisk, err := utils.GetPathOfDisk(diskname)
	if err != nil {
		return "", err
	}

	dotFileName := wd + "/graphviz/inode/inode.dot"
	outputImage := wd + "/graphviz/inode/" + name + ".svg"

	dotContent := `digraph Inodes {
		rankdir=LR;
		node [shape=plaintext, fontname="Arial", fontsize=12];
		edge [color="#4682B4", arrowhead=normal];`

	for i := range sb.S_inodes_count {
		// Leer el inode
		inode := &structures.Inode{}
		inode.ReadFromFile(absPathOfDisk, int64(sb.S_inode_start + int32(i)*sb.S_inode_s))

		// obtener tiempos legibles
		atimeStr := time.Unix(int64(inode.I_atime), 0).Format("2006-01-02 15:04:05")

		dotContent += fmt.Sprintf(`
			inode%d [label=<
        	<TABLE BORDER="1" CELLBORDER="0" CELLSPACING="0" CELLPADDING="4" ALIGN="LEFT">
				<TR>
					<TD COLSPAN="2" ALIGN="CENTER"><B>Inode %d</B></TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_uid</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_size</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_atime</B></TD>
					<TD ALIGN="RIGHT">%s</TD>
				</TR>
				<TR>
					<TD COLSPAN="2" ALIGN="LEFT">.</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_1</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_2</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_3</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_4</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_5</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_6</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_7</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_8</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_9</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_10</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_11</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_12</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_13</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_14</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_block_15</B></TD>
					<TD ALIGN="RIGHT">%d</TD>
				</TR>
				<TR>
					<TD COLSPAN="2" ALIGN="LEFT">.</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_type</B></TD>
					<TD ALIGN="RIGHT">%s</TD>
				</TR>
				<TR>
					<TD ALIGN="LEFT"><B>i_perm</B></TD>
					<TD ALIGN="RIGHT">%s</TD>
				</TR>

				<TR>
					<TD COLSPAN="2" ALIGN="LEFT">.</TD>
				</TR>
        	</TABLE>>];
			`, 
			i, i, inode.I_uid, inode.I_s, atimeStr,
			inode.I_block[0], inode.I_block[1], inode.I_block[2],
			inode.I_block[3], inode.I_block[4], inode.I_block[5],
			inode.I_block[6], inode.I_block[7], inode.I_block[8],
			inode.I_block[9], inode.I_block[10], inode.I_block[11],
			inode.I_block[12], inode.I_block[13], inode.I_block[14],
			string(inode.I_type[0]), string(inode.I_perm[:]))
	}

	for i := range (sb.S_inodes_count - 1) {
		dotContent += fmt.Sprintf(`inode%d -> inode%d;
		`, i, i+1)
	}
	dotContent += "}"

	file, err := os.Create(dotFileName)
	if err != nil {
		return "", fmt.Errorf("error creating mbr dot file: %v", err)
	}
	defer file.Close()

	_, err = file.WriteString(dotContent)
	if err != nil {
		return "", fmt.Errorf("error writing to file: %v", err)
	}

	cmd := exec.Command("dot", "-Tsvg", dotFileName, "-o", outputImage)
	err = cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error running Graphviz command: %v", err)
	}

	return outputImage, nil
}
