package structures

import "fmt"

type Partition struct {
	Part_status      [1]byte  // partition stauts -> '0' inactive, '1' active
	Part_type        [1]byte  // partition type -> P | E | L -> 0 by default
	Part_fit         [1]byte  // partition fit -> BF | FF | WF -> 0 by default
	Part_start       int32    // start byte of partition -> -1 by default
	Part_s           int32    // size	 of partition -> -1 by default
	Part_name        [16]byte // name of partition -> "0" by default
	Part_correlative int32    // partition correlative -> default -1 increase by 1 when mounted
	Part_id          [4]byte  // partition id -> 4 characters --> "0" by default
}

func (p *Partition) CreatePartition(typeP string, fit string, start int, size int, name string) {
	p.Part_status = [1]byte{'1'}
	p.Part_type = [1]byte{typeP[0]}
	p.Part_fit = [1]byte{fit[0]}
	p.Part_start = int32(start)
	p.Part_s = int32(size)

	// copiar el nombre a Part_name
	copy(p.Part_name[:], name)
}

func (p *Partition) MountPartitionInMemory(correlative int, id string) error {
	// Asignar correlativo a la partición
	p.Part_correlative = int32(correlative) + 1

	// Asignar ID a la partición
	copy(p.Part_id[:], id)

	return nil
}

func (p *Partition) Print() {
	fmt.Println("=====================================")
	fmt.Println("  -> Partition Name:", string(p.Part_name[:]))
	fmt.Println("  -> Status:", string(p.Part_status[:]))
	fmt.Println("  -> Type:", string(p.Part_type[:]))
	fmt.Println("  -> Fit:", string(p.Part_fit[:]))
	fmt.Println("  -> Start:", p.Part_start)
	fmt.Println("  -> Size:", p.Part_s)
	fmt.Println("  -> Correlative:", p.Part_correlative)
	fmt.Println("  -> ID:", string(p.Part_id[:]))
}
