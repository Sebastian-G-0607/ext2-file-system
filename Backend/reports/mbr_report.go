package reports

import (
	structures "Backend/structures"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func ReportMBR(mbr *structures.MBR, name string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dotFileName := wd + "/graphviz/mbr/mbr.dot"
	outputImage := wd + "/graphviz/mbr/" + name + ".png"

	dotContent := fmt.Sprintf(`digraph G {
        node [shape=plaintext]
        tabla [label=<
            <table border="0" cellborder="1" cellspacing="0" cellpadding="4" bgcolor="#E8F5E9">
                <tr><td colspan="2" bgcolor="#2E7D32"><font color="white"><b>MBR Report</b></font></td></tr>
                <tr><td bgcolor="#66BB6A"><b>mbr_tamano</b></td><td>%d</td></tr>
                <tr><td bgcolor="#66BB6A"><b>mrb_fecha_creacion</b></td><td>%s</td></tr>
                <tr><td bgcolor="#66BB6A"><b>mbr_disk_signature</b></td><td>%d</td></tr>
            `, mbr.Mbr_tamano, time.Unix(int64(mbr.Mbr_fecha_creacion), 0), mbr.Mbr_dsk_signature)

	// agregar particiones
	for i, part := range mbr.Mbr_partitions {
		Name := strings.TrimRight(string(part.Part_name[:]), "\x00")
		Status := rune(part.Part_status[0])
		Type := rune(part.Part_type[0])
		Fit := rune(part.Part_fit[0])

		// agregar a la tabla
		dotContent += fmt.Sprintf(`
				<tr><td colspan="2" bgcolor="#388E3C"><font color="white"><b>Partition %d</b></font></td></tr>
				<tr><td bgcolor="#66BB6A"><b>part_status</b></td><td>%c</td></tr>
				<tr><td bgcolor="#66BB6A"><b>part_type</b></td><td>%c</td></tr>
				<tr><td bgcolor="#66BB6A"><b>part_fit</b></td><td>%c</td></tr>
				<tr><td bgcolor="#66BB6A"><b>part_start</b></td><td>%d</td></tr>
				<tr><td bgcolor="#66BB6A"><b>part_size</b></td><td>%d</td></tr>
				<tr><td bgcolor="#66BB6A"><b>part_name</b></td><td>%s</td></tr>
			`, i+1, Status, Type, Fit, part.Part_start, part.Part_s, Name)
		if part.Part_type[0] == byte('E') {

		}
	}
	dotContent += "</table>>] }"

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
