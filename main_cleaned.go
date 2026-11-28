package main

import (
	"fmt"
	"log"
	"strconv"
	"strings"

	"github.com/jaypipes/ghw"
	"github.com/zeebo/blake3"
)

// pārbauda vai virkne ir tukša, nil vai unknown un tāpēc jāizlaiž no unhashed string
func IsEmptyOrUnknown(value string) bool {
	// apgriež atstarpes galos lai tukša ar atstarpēm arī skaitās tukša
	trimmed := strings.TrimSpace(value)
	// nil ģimenē šeit nozīmē tukšu, go string nevar būt nil bet var būt ""
	if trimmed == "" {
		return true
	}
	// salīdzina bez reģistra lai noķertu unknown, unknown, utt
	return strings.EqualFold(trimmed, "unknown")
}

// izmet no saraksta tukšās, nil un unknown virknes, atgriež tikai derīgās
func FilterStrings(values []string) []string {
	// ja saraksts ir nil vai tukšs tad nav ko tīrīt
	if len(values) == 0 {
		return nil
	}
	// te krāj tikai derīgās vērtības
	kept := make([]string, 0, len(values))
	// iet cauri visām un patur tikai tās kas nav tukšas vai unknown
	for _, value := range values {
		if !IsEmptyOrUnknown(value) {
			kept = append(kept, strings.TrimSpace(value))
		}
	}
	return kept
}

// patur viena procesora datus CpuCore struktūrai
type CpuCore struct {
	vendor       string
	model        string
	capabilities string
}

// patur visu procesoru kopumu CpuInfo struktūrai
type CpuInfo struct {
	cores       []CpuCore
	coreCount   uint32
	threadCount uint32
}

// saliek CpuInfo datus vienā unhashed string
func (c CpuInfo) Fingerprint() string {
	// te krāj katra core derīgos laukus
	parts := make([]string, 0, len(c.cores)*3+2)
	// iet cauri cores un liek kopā tikai derīgo ražotāju, modeli un iespējas
	for _, core := range c.cores {
		// iespējas var būt vairākas ar semikolu, tāpēc tīra katru atsevišķi
		caps := FilterStrings(strings.Split(core.capabilities, ";"))
		coreParts := FilterStrings([]string{core.vendor, core.model})
		if len(caps) > 0 {
			coreParts = append(coreParts, strings.Join(caps, ";"))
		}
		// ja viss core ir tukšs vai unknown tad izlaiž to pilnībā
		if len(coreParts) == 0 {
			continue
		}
		parts = append(parts, coreParts...)
	}
	// pieliek cores un threads skaitu tikai ja tie nav nulle
	if c.coreCount != 0 {
		parts = append(parts, strconv.FormatUint(uint64(c.coreCount), 10))
	}
	if c.threadCount != 0 {
		parts = append(parts, strconv.FormatUint(uint64(c.threadCount), 10))
	}
	// salīmē visu ar semikolu
	return strings.Join(parts, ";")
}

// nolasa cpu datus un atgriež CpuInfo struktūru
func GetCpuInfo() (CpuInfo, error) {
	// prasa sistēmai cpu sarakstu
	raw, err := ghw.CPU()
	if err != nil {
		return CpuInfo{}, fmt.Errorf("neizdevās nolasīt cpu datus: %w", err)
	}
	// pārbauda vai vispār ir atrasts kāds procesors
	if len(raw.Processors) < 1 {
		return CpuInfo{}, fmt.Errorf("nav atrasts neviens procesors")
	}
	// iet cauri visiem procesoriem un pārkopē vajadzīgos laukus
	cores := make([]CpuCore, 0, len(raw.Processors))
	for _, proc := range raw.Processors {
		// iztīra iespēju sarakstu lai unknown netiek iekšā
		caps := strings.Join(FilterStrings(proc.Capabilities), ";")
		cores = append(cores, CpuCore{
			vendor:       strings.TrimSpace(proc.Vendor),
			model:        strings.TrimSpace(proc.Model),
			capabilities: caps,
		})
	}
	// saliek visu struktūrā kopā ar cores un threads skaitu
	return CpuInfo{
		cores:       cores,
		coreCount:   raw.TotalCores,
		threadCount: raw.TotalHardwareThreads,
	}, nil
}

// patur operatīvās atmiņas datus MemoryInfo struktūrai
type MemoryInfo struct {
	serialNumbers []string
	vendor        string
	totalBytes    int64
	hugePageSize  uint64
	label         string
	location      string
}

// saliek MemoryInfo datus vienā unhashed string
func (m MemoryInfo) Fingerprint() string {
	// te krāj tikai derīgos laukus lai tukšais un unknown nemaisa hwid
	parts := make([]string, 0, len(m.serialNumbers)+5)
	// pieliek tikai derīgos sērijas numurus
	parts = append(parts, FilterStrings(m.serialNumbers)...)
	// pieliek ražotāju tikai ja tas nav tukšs vai unknown
	if !IsEmptyOrUnknown(m.vendor) {
		parts = append(parts, strings.TrimSpace(m.vendor))
	}
	// pieliek kopējo apjomu tikai ja tas nav nulle
	if m.totalBytes != 0 {
		parts = append(parts, strconv.FormatInt(m.totalBytes, 10))
	}
	// pieliek lapas izmēru tikai ja tas nav nulle
	if m.hugePageSize != 0 {
		parts = append(parts, strconv.FormatUint(m.hugePageSize, 10))
	}
	// pieliek marķējumu un ligzdu tikai ja tie nav tukši vai unknown
	if !IsEmptyOrUnknown(m.label) {
		parts = append(parts, strings.TrimSpace(m.label))
	}
	if !IsEmptyOrUnknown(m.location) {
		parts = append(parts, strings.TrimSpace(m.location))
	}
	// salīmē visu ar semikolu
	return strings.Join(parts, ";")
}

// nolasa atmiņas datus un atgriež MemoryInfo struktūru
func GetMemoryInfo() (MemoryInfo, error) {
	// prasa sistēmai atmiņas datus
	raw, err := ghw.Memory()
	if err != nil {
		return MemoryInfo{}, fmt.Errorf("neizdevās nolasīt atmiņas datus: %w", err)
	}
	// pārbauda vai ir atrasts vismaz viens modulis
	if len(raw.Modules) < 1 {
		return MemoryInfo{}, fmt.Errorf("nav atrasts neviens atmiņas modulis")
	}
	// savāc visu moduļu sērijas numurus
	numbers := make([]string, 0, len(raw.Modules))
	for _, mod := range raw.Modules {
		numbers = append(numbers, mod.SerialNumber)
	}
	// ražotāju, marķējumu un ligzdu ņem no pirmā moduļa
	first := raw.Modules[0]
	return MemoryInfo{
		serialNumbers: numbers,
		vendor:        first.Vendor,
		totalBytes:    raw.TotalPhysicalBytes,
		hugePageSize:  raw.DefaultHugePageSize,
		label:         first.Label,
		location:      first.Location,
	}, nil
}

// patur viena diska datus DiskInfo struktūrai
type DiskInfo struct {
	serialNumber string
	wwn          string
	sizeBytes    uint64
}

// patur visu disku kopumu StorageInfo struktūrai
type StorageInfo struct {
	disks []DiskInfo
}

// saliek StorageInfo datus vienā unhashed string
func (s StorageInfo) Fingerprint() string {
	// te krāj katra diska derīgos laukus
	parts := make([]string, 0, len(s.disks)*3)
	// iet cauri diskiem un liek kopā tikai derīgo sērijas numuru, wwn un izmēru
	for _, disk := range s.disks {
		diskParts := make([]string, 0, 3)
		if !IsEmptyOrUnknown(disk.serialNumber) {
			diskParts = append(diskParts, strings.TrimSpace(disk.serialNumber))
		}
		if !IsEmptyOrUnknown(disk.wwn) {
			diskParts = append(diskParts, strings.TrimSpace(disk.wwn))
		}
		if disk.sizeBytes != 0 {
			diskParts = append(diskParts, strconv.FormatUint(disk.sizeBytes, 10))
		}
		// ja viss disks ir tukšs vai unknown tad izlaiž to pilnībā
		if len(diskParts) == 0 {
			continue
		}
		parts = append(parts, diskParts...)
	}
	// salīmē visu ar semikolu
	return strings.Join(parts, ";")
}

// nolasa disku datus un atgriež StorageInfo struktūru
func GetStorageInfo() (StorageInfo, error) {
	// prasa sistēmai disku sarakstu
	raw, err := ghw.Block()
	if err != nil {
		return StorageInfo{}, fmt.Errorf("neizdevās nolasīt disku datus: %w", err)
	}
	// iet cauri diskiem un pārkopē vajadzīgos laukus
	disks := make([]DiskInfo, 0, len(raw.Disks))
	for _, d := range raw.Disks {
		disks = append(disks, DiskInfo{
			serialNumber: d.SerialNumber,
			wwn:          d.WWN,
			sizeBytes:    d.SizeBytes,
		})
	}
	return StorageInfo{disks: disks}, nil
}

// patur tīkla kartes datus NetworkInfo struktūrai
type NetworkInfo struct {
	isVirtual  bool
	macAddress string
}

// saliek NetworkInfo datus vienā unhashed string
func (n NetworkInfo) Fingerprint() string {
	// mac var būt tukšs vai unknown virtuālām kartēm, tad to izlaiž
	macs := FilterStrings([]string{n.macAddress})
	// te krāj bool kā tekstu un derīgo mac
	parts := []string{strconv.FormatBool(n.isVirtual)}
	parts = append(parts, macs...)
	// ja mac ir tukšs tad paliek tikai bool lai hwid nesaņem unknown
	return strings.Join(parts, ";")
}

// nolasa tīkla datus un atgriež NetworkInfo struktūru
func GetNetworkInfo() (NetworkInfo, error) {
	// prasa sistēmai tīkla karšu sarakstu
	raw, err := ghw.Network()
	if err != nil {
		return NetworkInfo{}, fmt.Errorf("neizdevās nolasīt tīkla datus: %w", err)
	}
	// pārbauda vai ir atrasta vismaz viena karte
	if len(raw.NICs) < 1 {
		return NetworkInfo{}, fmt.Errorf("nav atrasta neviena tīkla karte")
	}
	// ņem pirmo karti
	first := raw.NICs[0]
	return NetworkInfo{
		isVirtual:  first.IsVirtual,
		macAddress: first.MACAddress,
	}, nil
}

// patur ierīces datus no bios ProductInfo struktūrai
type ProductInfo struct {
	serialNumber string
	uuid         string
	vendor       string
	sku          string
	version      string
}

// saliek ProductInfo datus vienā unhashed string
func (p ProductInfo) Fingerprint() string {
	// izmet tukšās un unknown vērtības lai tās nemaisa hwid
	parts := FilterStrings([]string{
		p.serialNumber,
		p.uuid,
		p.vendor,
		p.sku,
		p.version,
	})
	// salīmē derīgās ar semikolu
	return strings.Join(parts, ";")
}

// nolasa ierīces datus un atgriež ProductInfo struktūru
func GetProductInfo() (ProductInfo, error) {
	// prasa sistēmai ierīces aprakstu
	raw, err := ghw.Product()
	if err != nil {
		return ProductInfo{}, fmt.Errorf("neizdevās nolasīt produkta datus: %w", err)
	}
	return ProductInfo{
		serialNumber: raw.SerialNumber,
		uuid:         raw.UUID,
		vendor:       raw.Vendor,
		sku:          raw.SKU,
		version:      raw.Version,
	}, nil
}

// patur pamatplates datus BaseboardInfo struktūrai
type BaseboardInfo struct {
	serialNumber string
	assetTag     string
}

// saliek BaseboardInfo datus vienā unhashed string
func (b BaseboardInfo) Fingerprint() string {
	// izmet tukšās un unknown vērtības lai tās nemaisa hwid
	parts := FilterStrings([]string{b.serialNumber, b.assetTag})
	// salīmē derīgās ar semikolu
	return strings.Join(parts, ";")
}

// nolasa pamatplates datus un atgriež BaseboardInfo struktūru
func GetBaseboardInfo() (BaseboardInfo, error) {
	// prasa sistēmai pamatplates datus
	raw, err := ghw.Baseboard()
	if err != nil {
		return BaseboardInfo{}, fmt.Errorf("neizdevās nolasīt pamatplates datus: %w", err)
	}
	return BaseboardInfo{
		serialNumber: raw.SerialNumber,
		assetTag:     raw.AssetTag,
	}, nil
}

// hash doto unhashed string ar blake3 un atgriež hex virkni
func HashToHwid(unhashed string) (string, error) {
	// neļauj hash tukšu string lai nedod maldinošu hwid no nekā
	if strings.TrimSpace(unhashed) == "" {
		return "", fmt.Errorf("tukšs unhashed string, nav ko hash")
	}
	// izveido jaunu hasher
	hasher := blake3.New()
	// padod hasher visu savākto unhashed string
	if _, err := hasher.WriteString(unhashed); err != nil {
		return "", fmt.Errorf("neizdevās ierakstīt datus hasher: %w", err)
	}
	// pārvērš hasher rezultātu hex tekstā
	return fmt.Sprintf("%x", hasher.Sum(nil)), nil
}

func main() {
	// nolasa CpuInfo struktūru
	cpu, err := GetCpuInfo()
	if err != nil {
		log.Fatal(err)
	}
	// nolasa MemoryInfo struktūru
	memory, err := GetMemoryInfo()
	if err != nil {
		log.Fatal(err)
	}
	// nolasa StorageInfo struktūru
	storage, err := GetStorageInfo()
	if err != nil {
		log.Fatal(err)
	}
	// nolasa NetworkInfo struktūru
	network, err := GetNetworkInfo()
	if err != nil {
		log.Fatal(err)
	}
	// nolasa ProductInfo struktūru
	product, err := GetProductInfo()
	if err != nil {
		log.Fatal(err)
	}
	// nolasa BaseboardInfo struktūru
	baseboard, err := GetBaseboardInfo()
	if err != nil {
		log.Fatal(err)
	}

	// katra struktūra pati prot atgriezt savu unhashed string, te tās saliek kopā
	// tukšie Fingerprint gabali dod tukšu string un tāpēc nemaisa gala hwid
	pieces := FilterStrings([]string{
		cpu.Fingerprint(),
		memory.Fingerprint(),
		storage.Fingerprint(),
		network.Fingerprint(),
		product.Fingerprint(),
		baseboard.Fingerprint(),
	})
	unhashed := strings.Join(pieces, ";")

	// izdrukā unhashed string lai var pārbaudīt kas salasīts
	log.Println("unhashed string: \n", unhashed)

	// hash unhashed string un iegūst gatavo hwid
	hwid, err := HashToHwid(unhashed)
	if err != nil {
		log.Fatal(err)
	}

	// izdrukā gatavo hwid
	log.Printf("tavs hwid ir: %s", hwid)
}
