package global

import "fmt"

type LoggedInUser struct {
	Uid			int32
	Username 	string
	Gid 		int32
	GroupName 	string
	PartitionId string
	DiskName 	string
}

func IsUserLoggedIn () bool {
	return CurrentUser.Username != "" || CurrentUser.PartitionId != ""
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