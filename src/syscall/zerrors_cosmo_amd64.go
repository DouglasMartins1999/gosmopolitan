// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Error constants for Cosmopolitan Libc on amd64.
// Cosmopolitan uses Linux error numbers.

//go:build cosmo && amd64

package syscall

const (
	AF_INET    = 0x2
	AF_INET6   = 0xa
	AF_LOCAL   = 0x1
	AF_NETLINK = 0x10
	AF_UNIX    = 0x1
	AF_UNSPEC  = 0x0

	DT_BLK     = 0x6
	DT_CHR     = 0x2
	DT_DIR     = 0x4
	DT_FIFO    = 0x1
	DT_LNK     = 0xa
	DT_REG     = 0x8
	DT_SOCK    = 0xc
	DT_UNKNOWN = 0x0
	DT_WHT     = 0xe

	EPOLLERR      = 0x8
	EPOLLET       = -0x80000000
	EPOLLHUP      = 0x10
	EPOLLIN       = 0x1
	EPOLLMSG      = 0x400
	EPOLLONESHOT  = 0x40000000
	EPOLLOUT      = 0x4
	EPOLLPRI      = 0x2
	EPOLLRDBAND   = 0x80
	EPOLLRDHUP    = 0x2000
	EPOLLRDNORM   = 0x40
	EPOLLWRBAND   = 0x200
	EPOLLWRNORM   = 0x100
	EPOLL_CLOEXEC = 0x80000
	EPOLL_CTL_ADD = 0x1
	EPOLL_CTL_DEL = 0x2
	EPOLL_CTL_MOD = 0x3

	FD_CLOEXEC = 0x1
	FD_SETSIZE = 0x400

	IFF_BROADCAST   = 0x2
	IFF_LOOPBACK    = 0x8
	IFF_MULTICAST   = 0x1000
	IFF_POINTOPOINT = 0x10
	IFF_RUNNING     = 0x40
	IFF_UP          = 0x1

	F_DUPFD         = 0x0
	F_DUPFD_CLOEXEC = 0x406
	F_GETFD         = 0x1
	F_GETFL         = 0x3
	F_GETLK         = 0x5
	F_GETOWN        = 0x9
	F_OK            = 0x0
	F_RDLCK         = 0x0
	F_SETFD         = 0x2
	F_SETFL         = 0x4
	F_SETLK         = 0x6
	F_SETLKW        = 0x7
	F_SETOWN        = 0x8
	F_SETPIPE_SZ    = 0x407
	F_UNLCK         = 0x2
	F_WRLCK         = 0x1
	LOCK_EX         = 0x2
	LOCK_NB         = 0x4
	LOCK_SH         = 0x1
	LOCK_UN         = 0x8

	IPPROTO_IP   = 0x0
	IPPROTO_IPV6 = 0x29
	IPPROTO_ICMP = 0x1
	IPPROTO_TCP  = 0x6
	IPPROTO_UDP  = 0x11

	IPV6_JOIN_GROUP     = 0x14
	IPV6_MULTICAST_IF   = 0x11
	IPV6_MULTICAST_LOOP = 0x13
	IPV6_UNICAST_HOPS   = 0x10
	IPV6_V6ONLY         = 0x1a

	IP_ADD_MEMBERSHIP = 0x23
	IP_MULTICAST_IF   = 0x20
	IP_MULTICAST_LOOP = 0x22
	IP_TOS            = 0x1
	IP_TTL            = 0x2

	O_ACCMODE   = 0x3
	O_APPEND    = 0x400
	O_ASYNC     = 0x2000
	O_CLOEXEC   = 0x80000
	O_CREAT     = 0x40
	O_DIRECTORY = 0x4000
	O_DSYNC     = 0x1000
	O_EXCL      = 0x80
	O_LARGEFILE = 0x20000
	O_NDELAY    = 0x800
	O_NOCTTY    = 0x100
	O_NOFOLLOW  = 0x8000
	O_NONBLOCK  = 0x800
	O_RDONLY    = 0x0
	O_RDWR      = 0x2
	O_SYNC      = 0x101000
	O_TRUNC     = 0x200
	O_WRONLY    = 0x1

	MAP_ANON    = 0x20
	MADV_RANDOM = 0x1
	MAP_PRIVATE = 0x2
	MAP_SHARED  = 0x1

	PROT_EXEC  = 0x4
	PROT_NONE  = 0x0
	PROT_READ  = 0x1
	PROT_WRITE = 0x2

	RLIMIT_AS     = 0x9
	RLIMIT_CORE   = 0x4
	RLIMIT_CPU    = 0x0
	RLIMIT_DATA   = 0x2
	RLIMIT_FSIZE  = 0x1
	RLIMIT_NOFILE = 0x7
	RLIMIT_STACK  = 0x3
	RLIM_INFINITY = -0x1

	RUSAGE_SELF = 0x0

	R_OK = 0x4

	SHUT_RD   = 0x0
	SHUT_RDWR = 0x2
	SHUT_WR   = 0x1

	SOCK_CLOEXEC   = 0x80000
	SOCK_DGRAM     = 0x2
	SOCK_NONBLOCK  = 0x800
	SOCK_RAW       = 0x3
	SOCK_SEQPACKET = 0x5
	SOCK_STREAM    = 0x1

	SOL_IP     = 0x0
	SOL_IPV6   = 0x29
	SOL_SOCKET = 0x1
	SOL_TCP    = 0x6

	SO_ACCEPTCONN = 0x1e
	SO_BROADCAST  = 0x6
	SO_DEBUG      = 0x1
	SO_DONTROUTE  = 0x5
	SO_ERROR      = 0x4
	SO_KEEPALIVE  = 0x9
	SO_LINGER     = 0xd
	SO_OOBINLINE  = 0xa
	SO_RCVBUF     = 0x8
	SO_RCVLOWAT   = 0x12
	SO_RCVTIMEO   = 0x14
	SO_REUSEADDR  = 0x2
	SO_REUSEPORT  = 0xf
	SOMAXCONN     = 0x1000
	SO_SNDBUF     = 0x7
	SO_SNDLOWAT   = 0x13
	SO_SNDTIMEO   = 0x15
	SO_TYPE       = 0x3

	MSG_CMSG_CLOEXEC = 0x40000000
	MSG_DONTWAIT     = 0x40
	MSG_OOB          = 0x1
	MSG_PEEK         = 0x2

	NETLINK_ROUTE = 0x0

	NLMSG_ALIGNTO = 0x4
	NLMSG_DONE    = 0x3
	NLMSG_ERROR   = 0x2
	NLMSG_HDRLEN  = 0x10
	NLM_F_DUMP    = 0x300
	NLM_F_REQUEST = 0x1

	SCM_CREDENTIALS = 0x2
	SCM_RIGHTS      = 0x1

	S_IEXEC  = 0x40
	S_IFBLK  = 0x6000
	S_IFCHR  = 0x2000
	S_IFDIR  = 0x4000
	S_IFIFO  = 0x1000
	S_IFLNK  = 0xa000
	S_IFMT   = 0xf000
	S_IFREG  = 0x8000
	S_IFSOCK = 0xc000
	S_IREAD  = 0x100
	S_IRGRP  = 0x20
	S_IROTH  = 0x4
	S_IRUSR  = 0x100
	S_IRWXG  = 0x38
	S_IRWXO  = 0x7
	S_IRWXU  = 0x1c0
	S_ISGID  = 0x400
	S_ISUID  = 0x800
	S_ISVTX  = 0x200
	S_IWGRP  = 0x10
	S_IWOTH  = 0x2
	S_IWRITE = 0x80
	S_IWUSR  = 0x80
	S_IXGRP  = 0x8
	S_IXOTH  = 0x1
	S_IXUSR  = 0x40

	TCP_NODELAY      = 0x1
	TCP_MAXSEG       = 0x2
	TCP_CORK         = 0x3
	TCP_KEEPIDLE     = 0x4
	TCP_KEEPINTVL    = 0x5
	TCP_KEEPCNT      = 0x6
	TCP_SYNCNT       = 0x7
	TCP_LINGER2      = 0x8
	TCP_DEFER_ACCEPT = 0x9
	TCP_WINDOW_CLAMP = 0xa
	TCP_INFO         = 0xb
	TCP_QUICKACK     = 0xc
	TCP_CONGESTION   = 0xd
	TCP_MD5SIG       = 0xe

	RTM_DELADDR  = 0x15
	RTM_DELLINK  = 0x11
	RTM_DELROUTE = 0x19
	RTM_GETADDR  = 0x16
	RTM_GETLINK  = 0x12
	RTM_NEWADDR  = 0x14
	RTM_NEWLINK  = 0x10
	RTM_NEWROUTE = 0x18

	RTA_ALIGNTO = 0x4

	TIOCGWINSZ = 0x5413
	TIOCNOTTY  = 0x5422
	TIOCSCTTY  = 0x540e
	TIOCSPGRP  = 0x5410

	WNOHANG    = 0x1
	WUNTRACED  = 0x2
	WCONTINUED = 0x8
	WEXITED    = 0x4
	WNOWAIT    = 0x1000000

	W_OK = 0x2
	X_OK = 0x1

	// inotify event masks (Linux values).
	IN_ACCESS        = 0x1
	IN_MODIFY        = 0x2
	IN_ATTRIB        = 0x4
	IN_CLOSE_WRITE   = 0x8
	IN_CLOSE_NOWRITE = 0x10
	IN_OPEN          = 0x20
	IN_MOVED_FROM    = 0x40
	IN_MOVED_TO      = 0x80
	IN_CREATE        = 0x100
	IN_DELETE        = 0x200
	IN_DELETE_SELF   = 0x400
	IN_MOVE_SELF     = 0x800
	IN_CLOSE         = IN_CLOSE_WRITE | IN_CLOSE_NOWRITE
	IN_MOVE          = IN_MOVED_FROM | IN_MOVED_TO
	IN_ALL_EVENTS    = 0xfff

	IN_UNMOUNT     = 0x2000
	IN_Q_OVERFLOW  = 0x4000
	IN_IGNORED     = 0x8000
	IN_ONLYDIR     = 0x1000000
	IN_DONT_FOLLOW = 0x2000000
	IN_EXCL_UNLINK = 0x4000000
	IN_MASK_CREATE = 0x10000000
	IN_MASK_ADD    = 0x20000000
	IN_ISDIR       = 0x40000000
	IN_ONESHOT     = 0x80000000

	// inotify_init1 flags.
	IN_CLOEXEC  = 0x80000 // O_CLOEXEC
	IN_NONBLOCK = 0x800   // O_NONBLOCK

	// SizeofInotifyEvent is the size of the Linux inotify_event struct.
	SizeofInotifyEvent = 16

	// kqueue constants for Darwin host.
	NOTE_DELETE   = 0x1
	NOTE_WRITE    = 0x2
	NOTE_EXTEND   = 0x4
	NOTE_ATTRIB   = 0x8
	NOTE_LINK     = 0x10
	NOTE_RENAME   = 0x20
	NOTE_REVOKE   = 0x40
	NOTE_FUNLOCK  = 0x100
	NOTE_SECONDS  = 0x1
	NOTE_USECONDS = 0x2
	NOTE_NSECONDS = 0x4

	EVFILT_VNODE = -1
	EV_ADD       = 0x1
	EV_DELETE    = 0x2
	EV_ENABLE    = 0x4
	EV_DISABLE   = 0x8
	EV_ONESHOT   = 0x10
	EV_CLEAR     = 0x20
	EV_DISPATCH  = 0x80
	EV_RECEIPT   = 0x40
	EV_ERROR     = 0x1000
	EV_EOF       = 0x8000

	// Additional POSIX, network and Linux-like constants.
	// Triaged subset inherited from zerrors_linux_arm64.go.

	// AF_*
	AF_BRIDGE  = 0x7
	AF_FILE    = 0x1
	AF_KEY     = 0xf
	AF_NETBEUI = 0xd
	AF_NETROM  = 0x6
	AF_PACKET  = 0x11
	AF_ROUTE   = 0x10

	// F_*
	F_EXLCK      = 0x4
	F_GETLEASE   = 0x401
	F_GETLK64    = 0x5
	F_GETOWN_EX  = 0x10
	F_GETPIPE_SZ = 0x408
	F_GETSIG     = 0xb
	F_LOCK       = 0x1
	F_NOTIFY     = 0x402
	F_SETLEASE   = 0x400
	F_SETLK64    = 0x6
	F_SETLKW64   = 0x7
	F_SETOWN_EX  = 0xf
	F_SETSIG     = 0xa
	F_SHLCK      = 0x8
	F_TEST       = 0x3
	F_TLOCK      = 0x2
	F_ULOCK      = 0x0

	// ICMPV6_*
	ICMPV6_FILTER = 0x1

	// IN_*
	IN_CLASSA_HOST   = 0xffffff
	IN_CLASSA_MAX    = 0x80
	IN_CLASSA_NET    = 0xff000000
	IN_CLASSA_NSHIFT = 0x18
	IN_CLASSB_HOST   = 0xffff
	IN_CLASSB_MAX    = 0x10000
	IN_CLASSB_NET    = 0xffff0000
	IN_CLASSB_NSHIFT = 0x10
	IN_CLASSC_HOST   = 0xff
	IN_CLASSC_NET    = 0xffffff00
	IN_CLASSC_NSHIFT = 0x8
	IN_LOOPBACKNET   = 0x7f

	// IP_*
	IP_ADD_SOURCE_MEMBERSHIP  = 0x27
	IP_BLOCK_SOURCE           = 0x26
	IP_DEFAULT_MULTICAST_LOOP = 0x1
	IP_DEFAULT_MULTICAST_TTL  = 0x1
	IP_DF                     = 0x4000
	IP_DROP_MEMBERSHIP        = 0x24
	IP_DROP_SOURCE_MEMBERSHIP = 0x28
	IP_FREEBIND               = 0xf
	IP_HDRINCL                = 0x3
	IP_IPSEC_POLICY           = 0x10
	IP_MAXPACKET              = 0xffff
	IP_MAX_MEMBERSHIPS        = 0x14
	IP_MF                     = 0x2000
	IP_MINTTL                 = 0x15
	IP_MSFILTER               = 0x29
	IP_MSS                    = 0x240
	IP_MTU                    = 0xe
	IP_MTU_DISCOVER           = 0xa
	IP_MULTICAST_ALL          = 0x31
	IP_MULTICAST_TTL          = 0x21
	IP_OFFMASK                = 0x1fff
	IP_OPTIONS                = 0x4
	IP_ORIGDSTADDR            = 0x14
	IP_PASSSEC                = 0x12
	IP_PKTINFO                = 0x8
	IP_PKTOPTIONS             = 0x9
	IP_PMTUDISC               = 0xa
	IP_PMTUDISC_DO            = 0x2
	IP_PMTUDISC_DONT          = 0x0
	IP_PMTUDISC_PROBE         = 0x3
	IP_PMTUDISC_WANT          = 0x1
	IP_RECVERR                = 0xb
	IP_RECVOPTS               = 0x6
	IP_RECVORIGDSTADDR        = 0x14
	IP_RECVRETOPTS            = 0x7
	IP_RECVTOS                = 0xd
	IP_RECVTTL                = 0xc
	IP_RETOPTS                = 0x7
	IP_RF                     = 0x8000
	IP_ROUTER_ALERT           = 0x5
	IP_TRANSPARENT            = 0x13
	IP_UNBLOCK_SOURCE         = 0x25
	IP_UNICAST_IF             = 0x32
	IP_XFRM_POLICY            = 0x11

	// IPPROTO_*
	IPPROTO_AH       = 0x33
	IPPROTO_BEETPH   = 0x5e
	IPPROTO_COMP     = 0x6c
	IPPROTO_DCCP     = 0x21
	IPPROTO_DSTOPTS  = 0x3c
	IPPROTO_EGP      = 0x8
	IPPROTO_ENCAP    = 0x62
	IPPROTO_ESP      = 0x32
	IPPROTO_FRAGMENT = 0x2c
	IPPROTO_GRE      = 0x2f
	IPPROTO_HOPOPTS  = 0x0
	IPPROTO_ICMPV6   = 0x3a
	IPPROTO_IDP      = 0x16
	IPPROTO_IGMP     = 0x2
	IPPROTO_IPIP     = 0x4
	IPPROTO_MH       = 0x87
	IPPROTO_MTP      = 0x5c
	IPPROTO_NONE     = 0x3b
	IPPROTO_PIM      = 0x67
	IPPROTO_PUP      = 0xc
	IPPROTO_RAW      = 0xff
	IPPROTO_ROUTING  = 0x2b
	IPPROTO_RSVP     = 0x2e
	IPPROTO_SCTP     = 0x84
	IPPROTO_TP       = 0x1d
	IPPROTO_UDPLITE  = 0x88

	// IPV6_*
	IPV6_2292DSTOPTS     = 0x4
	IPV6_2292HOPLIMIT    = 0x8
	IPV6_2292HOPOPTS     = 0x3
	IPV6_2292PKTINFO     = 0x2
	IPV6_2292PKTOPTIONS  = 0x6
	IPV6_2292RTHDR       = 0x5
	IPV6_ADDRFORM        = 0x1
	IPV6_ADD_MEMBERSHIP  = 0x14
	IPV6_AUTHHDR         = 0xa
	IPV6_CHECKSUM        = 0x7
	IPV6_DROP_MEMBERSHIP = 0x15
	IPV6_DSTOPTS         = 0x3b
	IPV6_HOPLIMIT        = 0x34
	IPV6_HOPOPTS         = 0x36
	IPV6_IPSEC_POLICY    = 0x22
	IPV6_JOIN_ANYCAST    = 0x1b
	IPV6_LEAVE_ANYCAST   = 0x1c
	IPV6_LEAVE_GROUP     = 0x15
	IPV6_MTU             = 0x18
	IPV6_MTU_DISCOVER    = 0x17
	IPV6_MULTICAST_HOPS  = 0x12
	IPV6_NEXTHOP         = 0x9
	IPV6_PKTINFO         = 0x32
	IPV6_PMTUDISC_DO     = 0x2
	IPV6_PMTUDISC_DONT   = 0x0
	IPV6_PMTUDISC_PROBE  = 0x3
	IPV6_PMTUDISC_WANT   = 0x1
	IPV6_RECVDSTOPTS     = 0x3a
	IPV6_RECVERR         = 0x19
	IPV6_RECVHOPLIMIT    = 0x33
	IPV6_RECVHOPOPTS     = 0x35
	IPV6_RECVPKTINFO     = 0x31
	IPV6_RECVRTHDR       = 0x38
	IPV6_RECVTCLASS      = 0x42
	IPV6_ROUTER_ALERT    = 0x16
	IPV6_RTHDR           = 0x39
	IPV6_RTHDRDSTOPTS    = 0x37
	IPV6_RTHDR_LOOSE     = 0x0
	IPV6_RTHDR_STRICT    = 0x1
	IPV6_RTHDR_TYPE_0    = 0x0
	IPV6_RXDSTOPTS       = 0x3b
	IPV6_RXHOPOPTS       = 0x36
	IPV6_TCLASS          = 0x43
	IPV6_XFRM_POLICY     = 0x23

	// MADV_*
	MADV_DODUMP      = 0x11
	MADV_DOFORK      = 0xb
	MADV_DONTDUMP    = 0x10
	MADV_DONTFORK    = 0xa
	MADV_DONTNEED    = 0x4
	MADV_HUGEPAGE    = 0xe
	MADV_HWPOISON    = 0x64
	MADV_MERGEABLE   = 0xc
	MADV_NOHUGEPAGE  = 0xf
	MADV_NORMAL      = 0x0
	MADV_REMOVE      = 0x9
	MADV_SEQUENTIAL  = 0x2
	MADV_UNMERGEABLE = 0xd
	MADV_WILLNEED    = 0x3

	// MAP_*
	MAP_ANONYMOUS  = 0x20
	MAP_DENYWRITE  = 0x800
	MAP_EXECUTABLE = 0x1000
	MAP_FILE       = 0x0
	MAP_FIXED      = 0x10
	MAP_GROWSDOWN  = 0x100
	MAP_HUGETLB    = 0x40000
	MAP_HUGE_MASK  = 0x3f
	MAP_HUGE_SHIFT = 0x1a
	MAP_LOCKED     = 0x2000
	MAP_NONBLOCK   = 0x10000
	MAP_NORESERVE  = 0x4000
	MAP_POPULATE   = 0x8000
	MAP_STACK      = 0x20000
	MAP_TYPE       = 0xf

	// MCL_*
	MCL_CURRENT = 0x1
	MCL_FUTURE  = 0x2

	// MSG_*
	MSG_CONFIRM    = 0x800
	MSG_CTRUNC     = 0x8
	MSG_DONTROUTE  = 0x4
	MSG_EOR        = 0x80
	MSG_ERRQUEUE   = 0x2000
	MSG_FASTOPEN   = 0x20000000
	MSG_FIN        = 0x200
	MSG_MORE       = 0x8000
	MSG_NOSIGNAL   = 0x4000
	MSG_PROXY      = 0x10
	MSG_RST        = 0x1000
	MSG_SYN        = 0x400
	MSG_TRUNC      = 0x20
	MSG_TRYHARD    = 0x4
	MSG_WAITALL    = 0x100
	MSG_WAITFORONE = 0x10000

	// NAME_*
	NAME_MAX = 0xff

	// O_*
	O_DIRECT  = 0x10000
	O_FSYNC   = 0x101000
	O_NOATIME = 0x40000
	O_PATH    = 0x200000
	O_RSYNC   = 0x101000
	O_TMPFILE = 0x410000

	// PRIO_*
	PRIO_PGRP    = 0x1
	PRIO_PROCESS = 0x0
	PRIO_USER    = 0x2

	// PROT_*
	PROT_GROWSDOWN = 0x1000000
	PROT_GROWSUP   = 0x2000000

	// RT_*
	RT_CLASS_DEFAULT = 0xfd
	RT_CLASS_LOCAL   = 0xff
	RT_CLASS_MAIN    = 0xfe
	RT_CLASS_MAX     = 0xff
	RT_CLASS_UNSPEC  = 0x0

	// RTF_*
	RTF_ADDRCLASSMASK = 0xf8000000
	RTF_ADDRCONF      = 0x40000
	RTF_ALLONLINK     = 0x20000
	RTF_BROADCAST     = 0x10000000
	RTF_CACHE         = 0x1000000
	RTF_DEFAULT       = 0x10000
	RTF_DYNAMIC       = 0x10
	RTF_FLOW          = 0x2000000
	RTF_GATEWAY       = 0x2
	RTF_HOST          = 0x4
	RTF_INTERFACE     = 0x40000000
	RTF_IRTT          = 0x100
	RTF_LINKRT        = 0x100000
	RTF_LOCAL         = 0x80000000
	RTF_MODIFIED      = 0x20
	RTF_MSS           = 0x40
	RTF_MTU           = 0x40
	RTF_MULTICAST     = 0x20000000
	RTF_NAT           = 0x8000000
	RTF_NOFORWARD     = 0x1000
	RTF_NONEXTHOP     = 0x200000
	RTF_NOPMTUDISC    = 0x4000
	RTF_POLICY        = 0x4000000
	RTF_REINSTATE     = 0x8
	RTF_REJECT        = 0x200
	RTF_STATIC        = 0x400
	RTF_THROW         = 0x2000
	RTF_UP            = 0x1
	RTF_WINDOW        = 0x80
	RTF_XRESOLVE      = 0x800

	// RUSAGE_*
	RUSAGE_CHILDREN = -0x1
	RUSAGE_THREAD   = 0x1

	// SCM_*
	SCM_TIMESTAMP    = 0x1d
	SCM_TIMESTAMPING = 0x25
	SCM_TIMESTAMPNS  = 0x23
	SCM_WIFI_STATUS  = 0x29

	// SIOCADDDLCI_*
	SIOCADDDLCI = 0x8980

	// SIOCADDMULTI_*
	SIOCADDMULTI = 0x8931

	// SIOCADDRT_*
	SIOCADDRT = 0x890b

	// SIOCATMARK_*
	SIOCATMARK = 0x8905

	// SIOCDARP_*
	SIOCDARP = 0x8953

	// SIOCDELDLCI_*
	SIOCDELDLCI = 0x8981

	// SIOCDELMULTI_*
	SIOCDELMULTI = 0x8932

	// SIOCDELRT_*
	SIOCDELRT = 0x890c

	// SIOCDEVPRIVATE_*
	SIOCDEVPRIVATE = 0x89f0

	// SIOCDIFADDR_*
	SIOCDIFADDR = 0x8936

	// SIOCDRARP_*
	SIOCDRARP = 0x8960

	// SIOCGARP_*
	SIOCGARP = 0x8954

	// SIOCGPGRP_*
	SIOCGPGRP = 0x8904

	// SIOCGRARP_*
	SIOCGRARP = 0x8961

	// SIOCGSTAMP_*
	SIOCGSTAMP = 0x8906

	// SIOCGSTAMPNS_*
	SIOCGSTAMPNS = 0x8907

	// SIOCPROTOPRIVATE_*
	SIOCPROTOPRIVATE = 0x89e0

	// SIOCRTMSG_*
	SIOCRTMSG = 0x890d

	// SIOCSARP_*
	SIOCSARP = 0x8955

	// SIOCSPGRP_*
	SIOCSPGRP = 0x8902

	// SIOCSRARP_*
	SIOCSRARP = 0x8962

	// SO_*
	SO_ATTACH_FILTER                 = 0x1a
	SO_BINDTODEVICE                  = 0x19
	SO_BSDCOMPAT                     = 0xe
	SO_BUSY_POLL                     = 0x2e
	SO_DETACH_FILTER                 = 0x1b
	SO_DOMAIN                        = 0x27
	SO_GET_FILTER                    = 0x1a
	SO_LOCK_FILTER                   = 0x2c
	SO_MARK                          = 0x24
	SO_MAX_PACING_RATE               = 0x2f
	SO_NOFCS                         = 0x2b
	SO_NO_CHECK                      = 0xb
	SO_PASSCRED                      = 0x10
	SO_PASSSEC                       = 0x22
	SO_PEEK_OFF                      = 0x2a
	SO_PEERCRED                      = 0x11
	SO_PEERNAME                      = 0x1c
	SO_PEERSEC                       = 0x1f
	SO_PRIORITY                      = 0xc
	SO_PROTOCOL                      = 0x26
	SO_RCVBUFFORCE                   = 0x21
	SO_RXQ_OVFL                      = 0x28
	SO_SECURITY_AUTHENTICATION       = 0x16
	SO_SECURITY_ENCRYPTION_NETWORK   = 0x18
	SO_SECURITY_ENCRYPTION_TRANSPORT = 0x17
	SO_SELECT_ERR_QUEUE              = 0x2d
	SO_SNDBUFFORCE                   = 0x20
	SO_TIMESTAMP                     = 0x1d
	SO_TIMESTAMPING                  = 0x25
	SO_TIMESTAMPNS                   = 0x23
	SO_WIFI_STATUS                   = 0x29

	// SOL_*
	SOL_AAL    = 0x109
	SOL_ATM    = 0x108
	SOL_DECNET = 0x105
	SOL_ICMPV6 = 0x3a
	SOL_IRDA   = 0x10a
	SOL_PACKET = 0x107
	SOL_RAW    = 0xff
	SOL_X25    = 0x106

	// TCP_*
	TCP_COOKIE_IN_ALWAYS     = 0x1
	TCP_COOKIE_MAX           = 0x10
	TCP_COOKIE_MIN           = 0x8
	TCP_COOKIE_OUT_NEVER     = 0x2
	TCP_COOKIE_PAIR_SIZE     = 0x20
	TCP_COOKIE_TRANSACTIONS  = 0xf
	TCP_FASTOPEN             = 0x17
	TCP_MAXWIN               = 0xffff
	TCP_MAX_WINSHIFT         = 0xe
	TCP_MD5SIG_MAXKEYLEN     = 0x50
	TCP_MSS                  = 0x200
	TCP_MSS_DEFAULT          = 0x218
	TCP_MSS_DESIRED          = 0x4c4
	TCP_QUEUE_SEQ            = 0x15
	TCP_REPAIR               = 0x13
	TCP_REPAIR_OPTIONS       = 0x16
	TCP_REPAIR_QUEUE         = 0x14
	TCP_S_DATA_IN            = 0x4
	TCP_S_DATA_OUT           = 0x8
	TCP_THIN_DUPACK          = 0x11
	TCP_THIN_LINEAR_TIMEOUTS = 0x10
	TCP_TIMESTAMP            = 0x18
	TCP_USER_TIMEOUT         = 0x12

	// WSTOPPED_*
	WSTOPPED = 0x2
)

// Errors
const (
	E2BIG           = Errno(0x7)
	EACCES          = Errno(0xd)
	EADDRINUSE      = Errno(0x62)
	EADDRNOTAVAIL   = Errno(0x63)
	EADV            = Errno(0x44)
	EAFNOSUPPORT    = Errno(0x61)
	EAGAIN          = Errno(0xb)
	EALREADY        = Errno(0x72)
	EBADE           = Errno(0x34)
	EBADF           = Errno(0x9)
	EBADFD          = Errno(0x4d)
	EBADMSG         = Errno(0x4a)
	EBADR           = Errno(0x35)
	EBADRQC         = Errno(0x38)
	EBADSLT         = Errno(0x39)
	EBFONT          = Errno(0x3b)
	EBUSY           = Errno(0x10)
	ECANCELED       = Errno(0x7d)
	ECHILD          = Errno(0xa)
	ECHRNG          = Errno(0x2c)
	ECOMM           = Errno(0x46)
	ECONNABORTED    = Errno(0x67)
	ECONNREFUSED    = Errno(0x6f)
	ECONNRESET      = Errno(0x68)
	EDEADLK         = Errno(0x23)
	EDEADLOCK       = Errno(0x23)
	EDESTADDRREQ    = Errno(0x59)
	EDOM            = Errno(0x21)
	EDOTDOT         = Errno(0x49)
	EDQUOT          = Errno(0x7a)
	EEXIST          = Errno(0x11)
	EFAULT          = Errno(0xe)
	EFBIG           = Errno(0x1b)
	EHOSTDOWN       = Errno(0x70)
	EHOSTUNREACH    = Errno(0x71)
	EHWPOISON       = Errno(0x85)
	EIDRM           = Errno(0x2b)
	EILSEQ          = Errno(0x54)
	EINPROGRESS     = Errno(0x73)
	EINTR           = Errno(0x4)
	EINVAL          = Errno(0x16)
	EIO             = Errno(0x5)
	EISCONN         = Errno(0x6a)
	EISDIR          = Errno(0x15)
	EISNAM          = Errno(0x78)
	EKEYEXPIRED     = Errno(0x7f)
	EKEYREJECTED    = Errno(0x81)
	EKEYREVOKED     = Errno(0x80)
	EL2HLT          = Errno(0x33)
	EL2NSYNC        = Errno(0x2d)
	EL3HLT          = Errno(0x2e)
	EL3RST          = Errno(0x2f)
	ELIBACC         = Errno(0x4f)
	ELIBBAD         = Errno(0x50)
	ELIBEXEC        = Errno(0x53)
	ELIBMAX         = Errno(0x52)
	ELIBSCN         = Errno(0x51)
	ELNRNG          = Errno(0x30)
	ELOOP           = Errno(0x28)
	EMEDIUMTYPE     = Errno(0x7c)
	EMFILE          = Errno(0x18)
	EMLINK          = Errno(0x1f)
	EMSGSIZE        = Errno(0x5a)
	EMULTIHOP       = Errno(0x48)
	ENAMETOOLONG    = Errno(0x24)
	ENAVAIL         = Errno(0x77)
	ENETDOWN        = Errno(0x64)
	ENETRESET       = Errno(0x66)
	ENETUNREACH     = Errno(0x65)
	ENFILE          = Errno(0x17)
	ENOANO          = Errno(0x37)
	ENOBUFS         = Errno(0x69)
	ENOCSI          = Errno(0x32)
	ENODATA         = Errno(0x3d)
	ENODEV          = Errno(0x13)
	ENOENT          = Errno(0x2)
	ENOEXEC         = Errno(0x8)
	ENOKEY          = Errno(0x7e)
	ENOLCK          = Errno(0x25)
	ENOLINK         = Errno(0x43)
	ENOMEDIUM       = Errno(0x7b)
	ENOMEM          = Errno(0xc)
	ENOMSG          = Errno(0x2a)
	ENONET          = Errno(0x40)
	ENOPKG          = Errno(0x41)
	ENOPROTOOPT     = Errno(0x5c)
	ENOSPC          = Errno(0x1c)
	ENOSR           = Errno(0x3f)
	ENOSTR          = Errno(0x3c)
	ENOSYS          = Errno(0x26)
	ENOTBLK         = Errno(0xf)
	ENOTCONN        = Errno(0x6b)
	ENOTDIR         = Errno(0x14)
	ENOTEMPTY       = Errno(0x27)
	ENOTNAM         = Errno(0x76)
	ENOTRECOVERABLE = Errno(0x83)
	ENOTSOCK        = Errno(0x58)
	ENOTSUP         = Errno(0x5f)
	ENOTTY          = Errno(0x19)
	ENOTUNIQ        = Errno(0x4c)
	ENXIO           = Errno(0x6)
	EOPNOTSUPP      = Errno(0x5f)
	EOVERFLOW       = Errno(0x4b)
	EOWNERDEAD      = Errno(0x82)
	EPERM           = Errno(0x1)
	EPFNOSUPPORT    = Errno(0x60)
	EPIPE           = Errno(0x20)
	EPROTO          = Errno(0x47)
	EPROTONOSUPPORT = Errno(0x5d)
	EPROTOTYPE      = Errno(0x5b)
	ERANGE          = Errno(0x22)
	EREMCHG         = Errno(0x4e)
	EREMOTE         = Errno(0x42)
	EREMOTEIO       = Errno(0x79)
	ERESTART        = Errno(0x55)
	ERFKILL         = Errno(0x84)
	EROFS           = Errno(0x1e)
	ESHUTDOWN       = Errno(0x6c)
	ESOCKTNOSUPPORT = Errno(0x5e)
	ESPIPE          = Errno(0x1d)
	ESRCH           = Errno(0x3)
	ESRMNT          = Errno(0x45)
	ESTALE          = Errno(0x74)
	ESTRPIPE        = Errno(0x56)
	ETIME           = Errno(0x3e)
	ETIMEDOUT       = Errno(0x6e)
	ETOOMANYREFS    = Errno(0x6d)
	ETXTBSY         = Errno(0x1a)
	EUCLEAN         = Errno(0x75)
	EUNATCH         = Errno(0x31)
	EUSERS          = Errno(0x57)
	EWOULDBLOCK     = Errno(0xb)
	EXDEV           = Errno(0x12)
	EXFULL          = Errno(0x36)
)

// Signals
const (
	SIGABRT   = Signal(0x6)
	SIGALRM   = Signal(0xe)
	SIGBUS    = Signal(0x7)
	SIGCHLD   = Signal(0x11)
	SIGCLD    = Signal(0x11)
	SIGCONT   = Signal(0x12)
	SIGFPE    = Signal(0x8)
	SIGHUP    = Signal(0x1)
	SIGILL    = Signal(0x4)
	SIGINT    = Signal(0x2)
	SIGIO     = Signal(0x1d)
	SIGIOT    = Signal(0x6)
	SIGKILL   = Signal(0x9)
	SIGPIPE   = Signal(0xd)
	SIGPOLL   = Signal(0x1d)
	SIGPROF   = Signal(0x1b)
	SIGPWR    = Signal(0x1e)
	SIGQUIT   = Signal(0x3)
	SIGSEGV   = Signal(0xb)
	SIGSTKFLT = Signal(0x10)
	SIGSTOP   = Signal(0x13)
	SIGSYS    = Signal(0x1f)
	SIGTERM   = Signal(0xf)
	SIGTRAP   = Signal(0x5)
	SIGTSTP   = Signal(0x14)
	SIGTTIN   = Signal(0x15)
	SIGTTOU   = Signal(0x16)
	SIGUNUSED = Signal(0x1f)
	SIGURG    = Signal(0x17)
	SIGUSR1   = Signal(0xa)
	SIGUSR2   = Signal(0xc)
	SIGVTALRM = Signal(0x1a)
	SIGWINCH  = Signal(0x1c)
	SIGXCPU   = Signal(0x18)
	SIGXFSZ   = Signal(0x19)
)

// Error table
var errors = [...]string{
	1:   "operation not permitted",
	2:   "no such file or directory",
	3:   "no such process",
	4:   "interrupted system call",
	5:   "input/output error",
	6:   "no such device or address",
	7:   "argument list too long",
	8:   "exec format error",
	9:   "bad file descriptor",
	10:  "no child processes",
	11:  "resource temporarily unavailable",
	12:  "cannot allocate memory",
	13:  "permission denied",
	14:  "bad address",
	15:  "block device required",
	16:  "device or resource busy",
	17:  "file exists",
	18:  "invalid cross-device link",
	19:  "no such device",
	20:  "not a directory",
	21:  "is a directory",
	22:  "invalid argument",
	23:  "too many open files in system",
	24:  "too many open files",
	25:  "inappropriate ioctl for device",
	26:  "text file busy",
	27:  "file too large",
	28:  "no space left on device",
	29:  "illegal seek",
	30:  "read-only file system",
	31:  "too many links",
	32:  "broken pipe",
	33:  "numerical argument out of domain",
	34:  "numerical result out of range",
	35:  "resource deadlock avoided",
	36:  "file name too long",
	37:  "no locks available",
	38:  "function not implemented",
	39:  "directory not empty",
	40:  "too many levels of symbolic links",
	42:  "no message of desired type",
	43:  "identifier removed",
	44:  "channel number out of range",
	45:  "level 2 not synchronized",
	46:  "level 3 halted",
	47:  "level 3 reset",
	48:  "link number out of range",
	49:  "protocol driver not attached",
	50:  "no CSI structure available",
	51:  "level 2 halted",
	52:  "invalid exchange",
	53:  "invalid request descriptor",
	54:  "exchange full",
	55:  "no anode",
	56:  "invalid request code",
	57:  "invalid slot",
	59:  "bad font file format",
	60:  "device not a stream",
	61:  "no data available",
	62:  "timer expired",
	63:  "out of streams resources",
	64:  "machine is not on the network",
	65:  "package not installed",
	66:  "object is remote",
	67:  "link has been severed",
	68:  "advertise error",
	69:  "srmount error",
	70:  "communication error on send",
	71:  "protocol error",
	72:  "multihop attempted",
	73:  "RFS specific error",
	74:  "bad message",
	75:  "value too large for defined data type",
	76:  "name not unique on network",
	77:  "file descriptor in bad state",
	78:  "remote address changed",
	79:  "can not access a needed shared library",
	80:  "accessing a corrupted shared library",
	81:  ".lib section in a.out corrupted",
	82:  "attempting to link in too many shared libraries",
	83:  "cannot exec a shared library directly",
	84:  "invalid or incomplete multibyte or wide character",
	85:  "interrupted system call should be restarted",
	86:  "streams pipe error",
	87:  "too many users",
	88:  "socket operation on non-socket",
	89:  "destination address required",
	90:  "message too long",
	91:  "protocol wrong type for socket",
	92:  "protocol not available",
	93:  "protocol not supported",
	94:  "socket type not supported",
	95:  "operation not supported",
	96:  "protocol family not supported",
	97:  "address family not supported by protocol",
	98:  "address already in use",
	99:  "cannot assign requested address",
	100: "network is down",
	101: "network is unreachable",
	102: "network dropped connection on reset",
	103: "software caused connection abort",
	104: "connection reset by peer",
	105: "no buffer space available",
	106: "transport endpoint is already connected",
	107: "transport endpoint is not connected",
	108: "cannot send after transport endpoint shutdown",
	109: "too many references: cannot splice",
	110: "connection timed out",
	111: "connection refused",
	112: "host is down",
	113: "no route to host",
	114: "operation already in progress",
	115: "operation now in progress",
	116: "stale file handle",
	117: "structure needs cleaning",
	118: "not a XENIX named type file",
	119: "no XENIX semaphores available",
	120: "is a named type file",
	121: "remote I/O error",
	122: "disk quota exceeded",
	123: "no medium found",
	124: "wrong medium type",
	125: "operation canceled",
	126: "required key not available",
	127: "key has expired",
	128: "key has been revoked",
	129: "key was rejected by service",
	130: "owner died",
	131: "state not recoverable",
	132: "operation not possible due to RF-kill",
	133: "memory page has hardware error",
}

// Signal table
var signals = [...]string{
	1:  "hangup",
	2:  "interrupt",
	3:  "quit",
	4:  "illegal instruction",
	5:  "trace/breakpoint trap",
	6:  "aborted",
	7:  "bus error",
	8:  "floating point exception",
	9:  "killed",
	10: "user defined signal 1",
	11: "segmentation fault",
	12: "user defined signal 2",
	13: "broken pipe",
	14: "alarm clock",
	15: "terminated",
	16: "stack fault",
	17: "child exited",
	18: "continued",
	19: "stopped (signal)",
	20: "stopped",
	21: "stopped (tty input)",
	22: "stopped (tty output)",
	23: "urgent I/O condition",
	24: "CPU time limit exceeded",
	25: "file size limit exceeded",
	26: "virtual timer expired",
	27: "profiling timer expired",
	28: "window changed",
	29: "I/O possible",
	30: "power failure",
	31: "bad system call",
}
