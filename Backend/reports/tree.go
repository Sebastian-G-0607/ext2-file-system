package reports

import (
	structures "Backend/structures"
	utils "Backend/utils"
	"fmt"
	"os"
	"os/exec"
)

func ReportTree(mbr *structures.MBR, sb *structures.SuperBlock, diskname string, name string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	absPathOfDisk, err := utils.GetPathOfDisk(diskname)
	if err != nil {
		return "", err
	}

	dotFileName := wd + "/graphviz/tree/tree.dot"
	outputImage := wd + "/graphviz/tree/" + name + ".svg"

	// deserializar el inodo raiz
	rootInode := &structures.Inode{}
	rootInode.ReadFromFile(absPathOfDisk, int64(sb.S_inode_start))

	dotContent := `digraph FS {
		rankdir=LR;
		splines=false;
		node [shape=plaintext fontname="Arial"];`
	
	dotContent +=rootInode.GenDot(0, absPathOfDisk, sb)
	dotContent += "\n}"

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
