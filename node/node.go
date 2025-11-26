package node

type Node struct {
	Name string 
	IPAddress string 
	NumberOfCores int 
	MemorySize int 
	MemoryAllocated int 
	DiskSize int
	DiskAllocated int 
	Role string 
	TaskCount int
}