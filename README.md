# hwid

neliels rīks kas uztaisa stabilu datora id no dzelžu datiem.

## faili

- `main.go` — pirmais variants
- `main_cleaned.go` — tīrītais variants ar struktūrām

## ko nolasa

- `CpuInfo` — procesori, cores un threads skaits
- `MemoryInfo` — atmiņas moduļi, apjoms, ražotājs, ligzda
- `StorageInfo` — diski, sērijas numurs, wwn, izmērs
- `NetworkInfo` — pirmā karte, mac un vai ir virtuāla
- `ProductInfo` — sērijas numurs, uuid, ražotājs, sku, versija
- `BaseboardInfo` — pamatplate, sērijas numurs un birka

katra struktūra pati prot atgriezt savu gabalu ar `Fingerprint()`.
tukšie, nil un `unknown` gabali tiek izmesti ārā lai nemaisa hwid.
gabali tiek salikti kopā vienā `unhashed string` un atdalīti ar `;`.

gala id ir `blake3` hex no `unhashed string`.

## palaišana

```bash
go run main_cleaned.go
```

vai uztaisi bināri:

```bash
go build -o hwid main_cleaned.go
./hwid
```

## piemērs

```text
unhashed string:
 AuthenticAMD;AMD Ryzen 5 5600H...;17179869184;...;90:2E:16:25:B2:FC;...

tavs hwid ir: 6bbd0a4cbbb7b95e35fde45a4aeb0ee653425c24ad5be936f5cedd563e9f7c39
```

## kļūdas

- ja `ghw` nevar nolasīt kādu sadaļu, programma apstājas ar `log.Fatal`
- ja viss `unhashed string` ir tukšs, `HashToHwid` atgriež kļūdu lai nedod hwid no nekā
