package commands

import global "Backend/global"

func ParseMountedCommand() (string, error) {
	mountedPartitions, err := GetMountedPartitions()
	if err != nil {
		return "", err
	}
	return "mounted -> mounted partitions:\n" + mountedPartitions, nil
}

func GetMountedPartitions() (string, error) {
	mountedPartitions := global.MountedPartitions

	if len(mountedPartitions) == 0 {
		return "no mounted partitions", nil
	}

	var result string
	for id := range mountedPartitions {
		result += "    - " + id + "\n"
	}

	return result, nil
}
