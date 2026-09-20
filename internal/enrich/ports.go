package enrich

import (
	"context"
	"net"
	"sort"
	"strconv"
	"sync"
	"time"
)

const (
	// portDialTimeout is paid once per host rather than once per port, since
	// every port is dialled concurrently.
	portDialTimeout = 300 * time.Millisecond

	// portConcurrency bounds simultaneous dials across one host.
	portConcurrency = 128
)

// CommonPorts are the TCP ports probed when port scanning is requested.
var CommonPorts = []int{
	80,    // http
	23,    // telnet
	443,   // https
	21,    // ftp
	22,    // ssh
	2222,  // ssh-alt
	8022,  // ssh-alt (termux)
	25,    // smtp
	3389,  // ms-wbt-server
	110,   // pop3
	445,   // microsoft-ds
	139,   // netbios-ssn
	143,   // imap
	53,    // domain
	135,   // msrpc
	3306,  // mysql
	8080,  // http-proxy
	1723,  // pptp
	111,   // rpcbind
	995,   // pop3s
	993,   // imaps
	5900,  // vnc
	1025,  // NFS-or-IIS
	587,   // submission
	8888,  // sun-answerbook
	199,   // smux
	1720,  // h323q931
	465,   // smtps
	548,   // afp
	113,   // ident
	81,    // hosts2-ns
	6001,  // X11:1
	10000, // snet-sensor-mgmt
	514,   // shell
	5060,  // sip
	179,   // bgp
	1026,  // LSA-or-nterm
	2000,  // cisco-sccp
	8443,  // https-alt
	8000,  // http-alt
	32768, // filenet-tms
	554,   // rtsp
	26,    // rsftp
	1433,  // ms-sql-s
	49152, // unknown
	2001,  // dc
	515,   // printer
	8008,  // http
	49154, // unknown
	1027,  // IIS
	5666,  // nrpe
	646,   // ldp
	5000,  // upnp
	5631,  // pcanywheredata
	631,   // ipp
	49153, // unknown
	8081,  // blackice-icecap
	2049,  // nfs
	88,    // kerberos-sec
	79,    // finger
	5800,  // vnc-http
	106,   // pop3pw
	2121,  // ccproxy-ftp
	1110,  // nfsd-status
	49155, // unknown
	6000,  // X11
	513,   // login
	990,   // ftps
	5357,  // wsdapi
	427,   // svrloc
	49156, // unknown
	543,   // klogin
	544,   // kshell
	5101,  // admdog
	144,   // news
	7,     // echo
	389,   // ldap
	8009,  // ajp13
	3128,  // squid-http
	444,   // snpp
	9999,  // abyss
	5009,  // airport-admin
	7070,  // realserver
	5190,  // aol
	3000,  // ppp
	5432,  // postgresql
	3986,  // mapper-ws_ethd
	1900,  // upnp
	13,    // daytime
	1029,  // ms-lsa
	9,     // discard
	6646,  // unknown
	5051,  // ida-agent
	49157, // unknown
	1028,  // unknown
	873,   // rsync
	1755,  // wms
	2717,  // pn-requester
	4899,  // radmin
	9100,  // jetdirect
	119,   // nntp
	37,    // time
}

// OpenPorts dials every port in ports concurrently and returns those that
// accept a connection, in ascending order.
func OpenPorts(ctx context.Context, ip string, ports []int) []int {
	var (
		mu   sync.Mutex
		wg   sync.WaitGroup
		open []int
	)
	sem := make(chan struct{}, portConcurrency)
	dialer := net.Dialer{Timeout: portDialTimeout}

	for _, port := range ports {
		wg.Add(1)
		sem <- struct{}{}
		go func(port int) {
			defer wg.Done()
			defer func() { <-sem }()

			conn, err := dialer.DialContext(ctx, "tcp", net.JoinHostPort(ip, strconv.Itoa(port)))
			if err != nil {
				return
			}
			conn.Close()

			mu.Lock()
			open = append(open, port)
			mu.Unlock()
		}(port)
	}

	wg.Wait()
	sort.Ints(open)
	return open
}
