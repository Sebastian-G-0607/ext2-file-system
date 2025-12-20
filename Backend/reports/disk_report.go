package reports

import (
	structures "Backend/structures"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func ReportDisk(mbr *structures.MBR, diskName string, name string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dotFileName := wd + "/graphviz/disk/disk.dot"
	outputImage := wd + "/graphviz/disk/" + name + ".svg"

	dotContent := `graph G {
		rankdir=LR;
		nodesep=0.5;
		pad=0.5;
		label="` + diskName + `";
		
		node [shape=plaintext, fontname="Arial", fontsize=12];

		struct1 [label=<
			<TABLE BORDER="1" CELLBORDER="1" CELLSPACING="0" CELLPADDING="10" COLOR="#4682B4">
				<TR>
					<TD ROWSPAN="2" WIDTH="60">MBR</TD>`

	var extendedPartition *structures.Partition
	// agregar particiones
	for _, part := range mbr.Mbr_partitions {
		var Type string
		if part.Part_type[0] == byte('P') {
			Type = "Primary"
			dotContent += fmt.Sprintf(`    <TD ROWSPAN="2" WIDTH="60">%s partition</TD>`, Type)
		} else if part.Part_type[0] == byte('E') {
			var logicas int

			ebr := &structures.EBR{}
			ebr.ReadFromFile(diskName, int32(part.Part_start))
			
			for ebr.Ebr_part_next != -1 {
				logicas++
				ebr.ReadFromFile(diskName, ebr.Ebr_part_next)
			}

			Type = "Extended"
			extendedPartition = &part
			dotContent += fmt.Sprintf(`    <TD COLSPAN="%d" WIDTH="60">%s partition</TD>`,logicas*2, Type)
		}
	}
	dotContent += `</TR>`

	// obtener el ebr si existe partición extendida
	if extendedPartition != nil {
		ebr := &structures.EBR{}
		ebr.ReadFromFile(diskName, int32(extendedPartition.Part_start))

		if ebr.Ebr_part_next != -1 {
			dotContent += `<TR>`
			for ebr.Ebr_part_next != -1 {
				dotContent += fmt.Sprintf(`
					<TD WIDTH="40">EBR</TD>
					<TD WIDTH="80">Logical<BR/><FONT POINT-SIZE="10">%s</FONT></TD>`, strings.Trim(string(ebr.Ebr_part_name[:]), "\x00 "))
				if ebr.Ebr_part_next == -1 {
					break
				}
				ebr.ReadFromFile(diskName, ebr.Ebr_part_next)
			}
			dotContent += `</TR>`
		}
	}

	dotContent += `</TABLE>>];}`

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
