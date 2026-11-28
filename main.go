package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/jaypipes/ghw"
	"github.com/zeebo/blake3"
)

func main() {
	hasher := blake3.New()

	cpu, err := ghw.CPU()
	if err != nil {
		log.Fatal("Couldn't get CPU Info")
	}

	// CPU sadaļa
	var cpuInfo []string

	// var capabilitiesCPU string
	var vendorCPU string
	var modelCPU string

	if len(cpu.Processors) < 1 {
		log.Fatal("No CPU found")
	}

	for cpu_id := range cpu.Processors {
		// CPU capabilities can be 0
		cpuCapabilitiesString := strings.Join(cpu.Processors[cpu_id].Capabilities, ";")
		// log.Println(cpuCapabilitiesString)
		cpuInfo = append(cpuInfo, cpu.Processors[cpu_id].Vendor, strings.TrimSpace(cpu.Processors[cpu_id].Model), cpuCapabilitiesString)
	}

	// log.Printf("CPU capability %s\n", strings.Join(cpuInfo, "|"))

	numCPUcores := strconv.FormatUint(uint64(cpu.TotalCores), 10)
	numCPUthreads := strconv.FormatUint(uint64(cpu.TotalHardwareThreads), 10)

	cpuInfo = append(cpuInfo, numCPUcores, numCPUthreads, modelCPU, vendorCPU)
	cpuInfoString := strings.Join(cpuInfo, ";")

	// RAM sadaļa
	var memInfo []string
	mem, err := ghw.Memory()
	if err != nil {
		log.Fatal("Failed getting ram info")
	}

	memSize := strconv.FormatInt(mem.TotalPhysicalBytes, 10)
	memPages := strconv.FormatUint(mem.DefaultHugePageSize, 10)

	var memSerialNum string
	var memVendor string
	var memLabel string
	var memLocation string

	if len(mem.Modules) < 1 {
		log.Fatal("No DIMMs found")
	}

	memVendor = mem.Modules[0].Vendor
	memLabel = mem.Modules[0].Label
	memLocation = mem.Modules[0].Location

	for dimm_id := range mem.Modules {
		memSerialNum += fmt.Sprintf("%s;", mem.Modules[dimm_id].SerialNumber)
	}

	memInfo = append(memInfo, memSerialNum, memVendor, memSize, memPages, memLabel, memLocation)
	memInfoString := strings.Join(memInfo, ";")

	var storageInfo []string
	storage, err := ghw.Block()
	if err != nil {
		log.Fatal("Failed to get Storage info")
	}

	disks := storage.Disks
	for disk_id := range disks {
		storageInfo = append(storageInfo, disks[disk_id].SerialNumber, disks[disk_id].WWN, strconv.FormatUint(storage.TotalSizeBytes, 10))
	}

	storageInfoString := strings.Join(storageInfo, ";")

	var networkInfo []string
	network, err := ghw.Network()
	if err != nil {
		log.Fatal("Couldn't get Network info")
	}

	nicIsVirtual := strconv.FormatBool(network.NICs[0].IsVirtual)
	if err != nil {
		log.Fatal("Failed to parse Is NIC virtual bool to string")
	}

	nicMAC := network.NICs[0].MACAddress

	networkInfo = append(networkInfo, nicIsVirtual, nicMAC)
	networkInfoString := strings.Join(networkInfo, ";")

	var productInfo []string
	product, err := ghw.Product()
	if err != nil {
		log.Fatal("Couldnt get product info")
	}

	productSerial := product.SerialNumber
	productUUID := product.UUID
	productVendor := product.Vendor
	productSKU := product.SKU
	productVersion := product.Version

	productInfo = append(productInfo, productSerial, productUUID, productVendor, productSKU, productVersion)
	productInfoString := strings.Join(productInfo, ";")

	var moboInfo []string
	mobo, err := ghw.Baseboard()
	if err != nil {
		log.Fatal("Failed to get motherboard info")
	}

	moboSerial := mobo.SerialNumber
	moboAsset := mobo.AssetTag

	moboInfo = append(moboInfo, moboSerial, moboAsset)
	moboInfoString := strings.Join(moboInfo, ";")

	unhashed_string := cpuInfoString + memInfoString + storageInfoString + networkInfoString + productInfoString + moboInfoString

	log.Println("Unhashed string: \n", unhashed_string)

	// unhashed_bytes := []byte(unhashed_string)

	_, err = hasher.WriteString(unhashed_string)
	if err != nil {
		log.Fatal("Failed to write data into hasher")
	}

	hwid := fmt.Sprintf("%x", hasher.Sum(nil))

	log.Printf("Your HWID is: %s", hwid)
}
