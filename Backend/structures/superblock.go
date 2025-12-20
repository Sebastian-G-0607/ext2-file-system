package structures

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"time"
)

type SuperBlock struct {
	S_filesystem_type   int32
	S_inodes_count      int32
	S_blocks_count      int32
	S_free_blocks_count int32
	S_free_inodes_count int32
	S_mtime             float32
	S_umtime            float32
	S_mnt_count         int32
	S_magic             int32
	S_inode_s           int32
	S_block_s           int32
	S_first_ino         int32		// offset de primer inodo libre
	S_first_blo         int32		// offset de primer bloque libre
	S_bm_inode_start    int32
	S_bm_block_start    int32
	S_inode_start       int32
	S_block_start       int32
	// bytes: 4*17 = 68 bytes
}

// escribir el superbloque en el archivo binario (inicio de la partición)
func (sb *SuperBlock) WriteToFile(path string, offset int64) error {
	file, err := os.OpenFile(path,os.O_RDWR|os.O_CREATE|os.O_SYNC,0644,)
	if err != nil {
		return err
	}
	defer file.Close()

	// mover el puntero
	_, err = file.Seek(offset, 0)
	if err != nil {
		return err
	}

	// serializar superbloque
	err = binary.Write(file, binary.LittleEndian, sb)
	if err != nil {
		return err
	}

	return nil
}

// leer superbloque desde el archivo binario (debe marcar inicio de la partición)
func (sb *SuperBlock) ReadFromFile(path string, offset int64) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Seek(offset, 0)
	if err != nil {
		return err
	}

	sbSize := binary.Size(sb)
	if sbSize <= 0 {
		return fmt.Errorf("invalid SuperBlock size: %d", sbSize)
	}

	buffer := make([]byte, sbSize)
	_, err = file.Read(buffer)
	if err != nil {
		return err
	}

	reader := bytes.NewReader(buffer)
	err = binary.Read(reader, binary.LittleEndian, sb)
	if err != nil {
		return err
	}

	return nil
}

func (sb *SuperBlock) Print() {
	fmt.Print(sb.ToString())
}

// ToString devuelve la representación textual del SuperBlock
func (sb *SuperBlock) ToString() string {
	mountTime := time.Unix(int64(sb.S_mtime), 0)
	// unmountTime := time.Unix(int64(sb.S_umtime), 0)

	var b strings.Builder
	b.WriteString("=====================================\n")
	b.WriteString(fmt.Sprintf("        -> filesystem type: %d\n", sb.S_filesystem_type))
	b.WriteString(fmt.Sprintf("        -> inodes count: %d\n", sb.S_inodes_count))
	b.WriteString(fmt.Sprintf("        -> blocks count: %d\n", sb.S_blocks_count))
	b.WriteString(fmt.Sprintf("        -> free blocks count: %d\n", sb.S_free_blocks_count))
	b.WriteString(fmt.Sprintf("        -> free inodes count: %d\n", sb.S_free_inodes_count))
	b.WriteString(fmt.Sprintf("        -> mount time: %s\n", mountTime.Format(time.RFC3339)))
	// b.WriteString(fmt.Sprintf("        -> unmount time: %s\n", unmountTime.Format(time.RFC3339)))
	b.WriteString(fmt.Sprintf("        -> mount count: %d\n", sb.S_mnt_count))
	b.WriteString(fmt.Sprintf("        -> magic: %d\n", sb.S_magic))
	b.WriteString(fmt.Sprintf("        -> inode size: %d\n", sb.S_inode_s))
	b.WriteString(fmt.Sprintf("        -> block size: %d\n", sb.S_block_s))
	b.WriteString(fmt.Sprintf("        -> first inode: %d\n", sb.S_first_ino))
	b.WriteString(fmt.Sprintf("        -> first block: %d\n", sb.S_first_blo))
	b.WriteString(fmt.Sprintf("        -> bitmap inode start: %d\n", sb.S_bm_inode_start))
	b.WriteString(fmt.Sprintf("        -> bitmap block start: %d\n", sb.S_bm_block_start))
	b.WriteString(fmt.Sprintf("        -> inode start: %d\n", sb.S_inode_start))
	b.WriteString(fmt.Sprintf("        -> block start: %d\n", sb.S_block_start))
	return b.String()
}

func (sb *SuperBlock) CreateBitMaps(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	// generar el bitmap de inodos
	_, err = file.Seek(int64(sb.S_bm_inode_start), 0)
	if err != nil {
		return err
	}

	// buffer de n '0'
	buffer := make([]byte, sb.S_free_inodes_count)
	for i := range buffer {
		buffer[i] = '0'
	}

	err = binary.Write(file, binary.LittleEndian, buffer)
	if err != nil {
		return err
	}

	// generar el bitmap de bloques
	_, err = file.Seek(int64(sb.S_bm_block_start), 0)
	if err != nil {
		return err
	}

	// 3n '0'
	buffer = make([]byte, sb.S_free_blocks_count)
	for i := range buffer {
		buffer[i] = '0'
	}

	err = binary.Write(file, binary.LittleEndian, buffer)
	if err != nil {
		return err
	}

	return nil
}

func (sb *SuperBlock) CreateUsersFile(path string) error {
	// crear el inodo raíz
	rootInode := &Inode{
		I_uid:   1,
		I_gid:   1,
		I_s:     0,
		I_atime: float32(time.Now().Unix()),
		I_ctime: float32(time.Now().Unix()),
		I_mtime: float32(time.Now().Unix()),
		I_block: [15]int32{sb.S_blocks_count, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
		I_type:  [1]byte{'0'},	// tipo carpeta
		I_perm:  [3]byte{'7', '7', '7'},
	}

	// serializar el inodo raíz
	err := rootInode.WriteToFile(path, int64(sb.S_first_ino))
	if err != nil {
		return err
	}

	// actualizar el bitmap de inodos
	err = sb.IncreaseInode(path)
	if err != nil {
		return err
	}

	// actualizar el superbloque
	sb.S_inodes_count++
	sb.S_free_inodes_count--
	sb.S_first_ino += sb.S_inode_s

	// creamos el bloque del Inodo Raíz
	rootBlock := &Folderblock{
		B_content: [4]Foldercontent{
			{B_name: [12]byte{'.'}, B_inodo: 0},      // directorio actual
			{B_name: [12]byte{'.', '.'}, B_inodo: 0}, // directorio padre
			{B_name: [12]byte{'-'}, B_inodo: -1},     // apuntador 1
			{B_name: [12]byte{'-'}, B_inodo: -1},     // apuntador 2
		},
	}

	// actualizar el bitmap de bloques
	err = sb.IncreaseBlock(path)
	if err != nil {
		return err
	}

	// serializar el bloque de carpeta raíz
	err = rootBlock.WriteToFile(path, int64(sb.S_first_blo))
	if err != nil {
		return err
	}

	// actualizar el superbloque
	sb.S_blocks_count++
	sb.S_free_blocks_count--
	sb.S_first_blo += sb.S_block_s

	// contenido inicial de users.txt
	usersText := "1,G,root\n1,U,root,root,123\n"

	// deserializar el inodo raíz
	err = rootInode.ReadFromFile(path, int64(sb.S_inode_start+0))
	if err != nil {
		return err
	}

	// actualizamos el inodo raíz
	rootInode.I_atime = float32(time.Now().Unix())

	// serializar el inodo raíz
	err = rootInode.WriteToFile(path, int64(sb.S_inode_start+0))
	if err != nil {
		return err
	}

	// deserializar el bloque de carpeta raíz
	err = rootBlock.ReadFromFile(path, int64(sb.S_block_start+0))
	if err != nil {
		return err
	}

	// actualizamos el bloque de carpeta raíz
	rootBlock.B_content[2] = Foldercontent{B_name: [12]byte{'u', 's', 'e', 'r', 's', '.', 't', 'x', 't'}, B_inodo: sb.S_inodes_count}

	// serializar el bloque de carpeta raíz
	err = rootBlock.WriteToFile(path, int64(sb.S_block_start+0))
	if err != nil {
		return err
	}

	// creamos el inodo users.txt
	usersInode := &Inode{
		I_uid:   1,
		I_gid:   1,
		I_s:     int32(len(usersText)),
		I_atime: float32(time.Now().Unix()),
		I_ctime: float32(time.Now().Unix()),
		I_mtime: float32(time.Now().Unix()),
		I_block: [15]int32{sb.S_blocks_count, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1, -1},
		I_type:  [1]byte{'1'},	// tipo archivo
		I_perm:  [3]byte{'7', '7', '7'},
	}

	// actualizar bitmap de inodos
	err = sb.IncreaseInode(path)
	if err != nil {
		return err
	}

	// serializar el inodo users.txt
	err = usersInode.WriteToFile(path, int64(sb.S_first_ino))
	if err != nil {
		return err
	}

	// actualizamos el superbloque
	sb.S_inodes_count++
	sb.S_free_inodes_count--
	sb.S_first_ino += sb.S_inode_s

	// creamos el bloque de users.txt
	usersBlock := &Fileblock{
		B_content: [64]byte{},
	}
	// copiamos el texto de usuarios en el bloque
	copy(usersBlock.B_content[:], usersText)

	// serializar el bloque de users.txt
	err = usersBlock.WriteToFile(path, int64(sb.S_first_blo))
	if err != nil {
		return err
	}

	// actualizar el bitmap de bloques
	err = sb.IncreaseBlock(path)
	if err != nil {
		return err
	}

	sb.S_blocks_count++
	sb.S_free_blocks_count--
	sb.S_first_blo += sb.S_block_s

	return nil
}

func (sb *SuperBlock) IncreaseInode(path string) error {
	file, err := os.OpenFile(path, os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Seek(int64(sb.S_bm_inode_start)+int64(sb.S_inodes_count), 0)
	if err != nil {
		return err
	}

	// marcar como usado el inodo
	_, err = file.Write([]byte{'1'})
	if err != nil {
		return err
	}

	return nil
}

func (sb *SuperBlock) IncreaseBlock(path string) error {
	file, err := os.OpenFile(path, os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.Seek(int64(sb.S_bm_block_start)+int64(sb.S_blocks_count), 0)
	if err != nil {
		return err
	}

	// marcar como usado el bloque
	_, err = file.Write([]byte{'1'})
	if err != nil {
		return err
	}

	return nil
}