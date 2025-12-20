package reports

import (
	structures "Backend/structures"
	"fmt"
	"os"
	"os/exec"
	"time"
)

func ReportSB(sb *structures.SuperBlock, name string, diskName string) (string, error) {
	wd, err := os.Getwd()
	if err != nil {
		return "", err
	}

	dotFileName := wd + "/graphviz/superblock/superblock.dot"
	outputImage := wd + "/graphviz/superblock/" + name + ".svg"

	mtime := time.Unix(int64(sb.S_mtime), 0)
	umtime := time.Unix(int64(sb.S_umtime), 0)

	dotContent := fmt.Sprintf(`digraph G {
        node [shape=plaintext]
        tabla [label=<
            <table border="0" cellborder="1" cellspacing="0" cellpadding="4" bgcolor="#faf600ff">
                <tr><td colspan="2" bgcolor="#d9d619ff"><font color="white"><b>Superblock Report</b></font></td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_diskname</b></td><td>%s</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_filesystem_type</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_inodes_count</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_blocks_count</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_free_blocks_count</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_free_inodes_count</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_mtime</b></td><td>%s</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_umtime</b></td><td>%s</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_mnt_count</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_magic</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_inode_size</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_block_size</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_first_inode</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_first_block</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_bitmap_inodes_start</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_bitmap_blocks_start</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_inode_start</b></td><td>%d</td></tr>
                <tr><td bgcolor="#f1f17eff"><b>sb_block_start</b></td><td>%d</td></tr>


            `, diskName, sb.S_filesystem_type, sb.S_inodes_count, sb.S_blocks_count, sb.S_free_blocks_count, sb.S_free_inodes_count,
		mtime.Format(time.RFC3339), umtime.Format(time.RFC3339), sb.S_mnt_count, sb.S_magic,
		sb.S_inode_s, sb.S_block_s, sb.S_first_ino, sb.S_first_blo, sb.S_bm_inode_start,
		sb.S_bm_block_start, sb.S_inode_start, sb.S_block_start)
	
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

	cmd := exec.Command("dot", "-Tsvg", dotFileName, "-o", outputImage)
	err = cmd.Run()
	if err != nil {
		return "", fmt.Errorf("error running Graphviz command: %v", err)
	}

	return "", nil
}