package reports

import (
	structures "Backend/structures"
	utils "Backend/utils"
	"bytes"
	"fmt"
	"os"
	"os/exec"
)

func ReportBlock(sb *structures.SuperBlock, diskname string, name string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	absPathOfDisk, err := utils.GetPathOfDisk(diskname)
	if err != nil {
		return "", err
	}

	dotFileName := wd + "/graphviz/block/block.dot"
	outputImage := wd + "/graphviz/block/" + name + ".svg"

	dotContent := `digraph Blocks {
		rankdir=LR;
		node [shape=plaintext, fontname="Arial", fontsize=12];
		edge [color="#4682B4", arrowhead=normal];`

	for i := range sb.S_inodes_count {
		// leer inodo
		inode := &structures.Inode{}
		inode.ReadFromFile(absPathOfDisk, int64(sb.S_inode_start+int32(i)*sb.S_inode_s))
		if inode.I_type[0] == '0' { // de carpeta
			for j := 0; j < 12; j++ {
				if inode.I_block[j] != -1 {
					// graficar
					block := &structures.Folderblock{}
					block.ReadFromFile(absPathOfDisk, int64(sb.S_block_start+inode.I_block[j]*sb.S_block_s))
					// agregar al dotContent
					dotContent += fmt.Sprintf(`
						block%d [label=<
        					<TABLE BORDER="1" CELLBORDER="0" CELLSPACING="0" CELLPADDING="4" ALIGN="LEFT">
								<TR>
									<TD COLSPAN="2" ALIGN="CENTER"><B>Folder Block %d</B></TD>
								</TR>
								<TR>
									<TD ALIGN="LEFT"><B>%s</B></TD>
									<TD ALIGN="RIGHT"><B>%d</B></TD>
								</TR>
								<TR>
									<TD ALIGN="LEFT"><B>%s</B></TD>
									<TD ALIGN="RIGHT"><B>%d</B></TD>
								</TR>
								<TR>
									<TD ALIGN="LEFT"><B>%s</B></TD>
									<TD ALIGN="RIGHT"><B>%d</B></TD>
								</TR>
								<TR>
									<TD ALIGN="LEFT"><B>%s</B></TD>
									<TD ALIGN="RIGHT"><B>%d</B></TD>
								</TR>
							</TABLE>>];`,
						inode.I_block[j], inode.I_block[j],
						string(bytes.TrimRight(block.B_content[0].B_name[:], "\x00")), block.B_content[0].B_inodo,
						string(bytes.TrimRight(block.B_content[1].B_name[:], "\x00")), block.B_content[1].B_inodo,
						string(bytes.TrimRight(block.B_content[2].B_name[:], "\x00")), block.B_content[2].B_inodo,
						string(bytes.TrimRight(block.B_content[3].B_name[:], "\x00")), block.B_content[3].B_inodo,
					)
				}
			}
		} else if inode.I_type[0] == '1' { // de archivo
			for j := 0; j < 12; j++ {
				if inode.I_block[j] != -1 {
					// graficar
					block := &structures.Fileblock{}
					block.ReadFromFile(absPathOfDisk, int64(sb.S_block_start+inode.I_block[j]*sb.S_block_s))

					// Dividir el contenido en 4 líneas de 16 bytes
					line1 := string(bytes.TrimRight(block.B_content[0:16], "\x00"))
					line2 := string(bytes.TrimRight(block.B_content[16:32], "\x00"))
					line3 := string(bytes.TrimRight(block.B_content[32:48], "\x00"))
					line4 := string(bytes.TrimRight(block.B_content[48:64], "\x00"))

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

					// agregar al dotContent
					dotContent += fmt.Sprintf(`
						block%d [label=<
						<TABLE BORDER="1" CELLBORDER="0" CELLSPACING="0" CELLPADDING="4">
							<TR>
								<TD ALIGN="LEFT">
									<B>File Block %d</B><BR/>
									%s
								</TD>
							</TR>
						</TABLE>
					>];`, inode.I_block[j], inode.I_block[j], rows)
				}
			}
		}
	}

	for i := range sb.S_blocks_count - 1 {
		dotContent += fmt.Sprintf(`block%d -> block%d;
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
