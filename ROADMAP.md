# netboop Roadmap

## Current State
- ARP scan (raw packets)
- TCP sweep (common ports)
- ICMP ping
- ARP table parsing
- MAC vendor lookup
- Works on Linux, needs root for ARP

## Core Idea: Wrapper Architecture

Don't reimplement nmap - use it. Add discovery protocols nmap doesn't have.

```
netboop finds devices → optional deep scan with nmap
```

## Discovery Protocols to Add

### 1. SSDP/UPnP (Easy, high value)
- Multicast to 239.255.255.250:1900
- Finds: Smart TVs, game consoles, Plex, routers, IoT devices
- Library: `github.com/koron/go-ssdp`

### 2. mDNS/Bonjour (Medium complexity)
- Multicast to 224.0.0.251:5353
- Finds: Apple devices, Chromecasts, printers, smart speakers
- Library: `github.com/hashicorp/mdns` or `github.com/grandcat/zeroconf`

### 3. NetBIOS (Easy, Windows networks)
- UDP 137
- Finds: Windows computers, Samba shares
- Library: `github.com/stacktitan/smb`

## Why Multi-Layer Works

| Device Type | nmap | ARP | mDNS | SSDP | NetBIOS |
|------------|------|-----|------|------|---------|
| Smart TV (filtered) | ❌ | ✅ | ❌ | ✅ | ❌ |
| iPhone (filtered) | ❌ | ✅ | ✅ | ❌ | ❌ |
| Windows PC | ✅ | ✅ | ❌ | ❌ | ✅ |
| Chromecast | ❌ | ✅ | ✅ | ✅ | ❌ |

Each protocol catches different devices.

## Feature Roadmap

### Phase 1: Discovery (2-3 weeks)
1. Add SSDP discovery
2. Add mDNS discovery
3. Add NetBIOS enumeration
4. Unified device registry (merge all sources)

### Phase 2: Deep Scanning (1-2 weeks)
1. nmap wrapper (`netboop deep <ip>`)
2. Parse nmap XML output
3. Merge with discovery data

### Phase 3: Persistence (1 week)
1. SQLite database
2. Track scan history
3. `netboop diff` - show changes
4. JSON/CSV export

### Phase 4: Future
- Custom CIDR support (not just /24)
- Monitoring mode (`netboop watch`)
- CVE lookups for detected services
- macOS/Windows support

## Commands After Implementation

```bash
netboop                    # Fast discovery (current + new protocols)
netboop --fast             # ARP only
netboop deep <ip>          # Full nmap scan
netboop deep --all         # Scan everything found
netboop --json             # Export results
netboop diff               # Compare to last scan
netboop watch              # Monitor for changes
```

## Technical Notes

**Device struct needs:**
```go
type Device struct {
    IP           string
    MAC          string
    Hostname     string
    Vendor       string
    FriendlyName string   // From mDNS/SSDP
    DeviceType   string   // TV, Printer, etc.
    Manufacturer string   // From SSDP XML
    Model        string
    Services     []string // mDNS services
    OpenPorts    []int
    Sources      []string // ARP, TCP, mDNS, SSDP...
}
```

**nmap integration:**
```go
cmd := exec.Command("nmap", "-sV", "-O", "-p-", "--script", "vuln", "-oX", "-", ip)
output, _ := cmd.Output()
// Parse XML, merge with device data
```

## Priority

1. **SSDP** - Easy, catches most smart home stuff
2. **JSON export** - For automation
3. **nmap wrapper** - Leverage existing power
4. **mDNS** - Apple/Chromecast ecosystem
5. **Database** - Track changes

## Goal

Be the best tool for "what's on my LAN?" question. Let nmap handle "how vulnerable is it?"
