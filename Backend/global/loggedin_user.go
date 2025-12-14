package global

import "fmt"

type LoggedInUser struct {
	Uid			string
	Username 	string
	Gid 		string
	GroupName 	string
	PartitionId string
	DiskName 	string
}

func (lu *LoggedInUser) Print() {
	fmt.Println("")
	fmt.Println("Logged In User:")
	fmt.Println(" UID: ", lu.Uid)
	fmt.Println(" Username: ", lu.Username)
	fmt.Println(" GID: ", lu.Gid)
	fmt.Println(" Group Name: ", lu.GroupName)
	fmt.Println(" Partition ID: ", lu.PartitionId)
	fmt.Println(" Disk Name: ", lu.DiskName)
}


var (
	CurrentUser LoggedInUser
)