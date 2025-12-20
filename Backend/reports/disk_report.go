package reports

import (
	structures "Backend/structures"
	"fmt"
	"os"
	"os/exec"
)

func ReportDisk(mbr *structures.MBR, diskName string, name string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dotFileName := wd + "/graphviz/disk/disk.dot"
	outputImage := wd + "/graphviz/disk/" + name + ".png"

	dotContent := `digraph G {
		rankdir=LR;
		nodesep=0.5;
		pad=0.5;
		label="` + diskName + `";
		
		node [shape=plaintext, fontname="Arial", fontsize=12];

		struct1 [label=<
			<TABLE BORDER="1" CELLBORDER="1" CELLSPACING="0" CELLPADDING="10" COLOR="#4682B4">
				<TR>
					<TD ROWSPAN="2" WIDTH="60">MBR</TD>`
	
	// agregar particiones
	for _, part := range mbr.Mbr_partitions {
		var Type string
		if part.Part_type[0] == byte('P') {
			Type = "Primary"
		} else if part.Part_type[0] == byte('E') {
			Type = "Extended"
		} else {
			Type = "Logical"
		}
		dotContent += fmt.Sprintf(`
				<TD WIDTH="60">%s partition</TD>`, Type)
	}
	dotContent += `</TR></TABLE>>];}`

	file, err := os.Create(dotFileName)
	if err != nil {
		return "", fmt.Errorf("error creating mbr dot file: %v", err)
	}
	defer file.Close()

	_, err = file.WriteString(dotContent)
	if err != nil {
		return "", fmt.Errorf("error writing to file: %v", err)
	}

	cmd := exec.Command("dot", "-Tpng", dotFileName, "-o", outputImage)
	err = cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error running Graphviz command: %v", err)
	}

	return outputImage, nil
}