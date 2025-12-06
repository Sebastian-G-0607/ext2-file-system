package structures

type Partition struct {
	Part_status      	[1]byte
	Part_type        	[1]byte
	Part_fit         	[1]byte
	Part_start       	int32
	Part_s           	int32
	Part_name        	[16]byte
	Part_correlative 	int32
	Part_id		  	 	[4]byte
}