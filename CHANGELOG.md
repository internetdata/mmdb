# Changelog

What each release changed for you, newest first. Each line is a commit's summary, linked to its full description and diff. 1.0.0, the first release, is described by the commits up to its tag.

## 1.14.2 - 2027-01-02

### Fixes

- export: check input and format before creating the output file ([`9d71db8`](https://github.com/internetdata/mmdb/commit/9d71db8bc62c01e23bdacbd1aa6e24d705556fde))

## 1.14.1 - 2026-12-30

### Fixes

- Ignore unprintable fields outside CSV and TSV columns ([`2da5338`](https://github.com/internetdata/mmdb/commit/2da533897c75a858dd375d7dffe3090147c2f88d))

## 1.14.0 - 2026-12-28

### Features

- read: name an argument it can't use, without --exit-status too ([`4afba76`](https://github.com/internetdata/mmdb/commit/4afba76a4bfecb1be3167066750d62e48a33ac89))

## 1.13.1 - 2026-12-28

### Fixes

- read --exit-status: exit 1 for a record it found but can't show ([`fa11b50`](https://github.com/internetdata/mmdb/commit/fa11b5072442a153a14af77836216281a91b2982))
- As CSV or TSV, keep a record's other columns beside a NaN ([`55e7b50`](https://github.com/internetdata/mmdb/commit/55e7b508524ff33c9e40f81447d4a40248521199))
- Take maxminddb-golang 2.10.1: bound the walk of a malicious file ([`c2f25d3`](https://github.com/internetdata/mmdb/commit/c2f25d3c6250c9f20d1ec7f9b6bce166230ecb7a))
- Take mmdbwriter v2 as of 2026-12-21 ([`0b94bcc`](https://github.com/internetdata/mmdb/commit/0b94bcccd66773e18f765557efa099230701f42d))

## 1.13.0 - 2026-12-24

### Features

- read: add --exit-status, to exit 3 when an address has no answer ([`7bd241a`](https://github.com/internetdata/mmdb/commit/7bd241a4355af5ccb911b3aebf81a23c6a32992c))

### Fixes

- diff: report a network the new file lost, whatever gap it leaves ([`e742b67`](https://github.com/internetdata/mmdb/commit/e742b6766bffcfccbafdea13a7a92e68b7c76d86))

## 1.12.0 - 2026-12-24

### Breaking changes

- read: with an address or a file given, read standard input only at a "-" ([`ca0a0d3`](https://github.com/internetdata/mmdb/commit/ca0a0d35c05305205ac5ef049a3e938efc9af8cd))

## 1.11.6 - 2026-12-24

### Fixes

- Installing completion again repairs fish, bash and zsh ([`1c86dfd`](https://github.com/internetdata/mmdb/commit/1c86dfd633a3f8592b4a90ebc3b455f0b825639e))

## 1.11.5 - 2026-12-23

### Fixes

- Completion keeps working after an upgrade that moves the binary ([`2587485`](https://github.com/internetdata/mmdb/commit/25874850c7ffc01f7f8997db5335f2468098422f))

## 1.11.4 - 2026-12-21

### Fixes

- Take mmdbwriter v2 as of 2026-12-16 ([`d7d7965`](https://github.com/internetdata/mmdb/commit/d7d79658380a3b99671180ba86e97ac598f80c1b))

## 1.11.3 - 2026-12-14

### Fixes

- Build with Go 1.27.5 ([`50eac6c`](https://github.com/internetdata/mmdb/commit/50eac6c31a4dcd36a0ba0ff4a03ec49b18fca12c))
- Take maxminddb-golang 2.10.0: refuse corrupt metadata on open ([`cbbd483`](https://github.com/internetdata/mmdb/commit/cbbd4838c5b846618562574b1acd830c19d7fc72))

## 1.11.2 - 2026-12-07

### Fixes

- Take mmdbwriter v2 as of 2026-12-02 ([`34d900a`](https://github.com/internetdata/mmdb/commit/34d900aa238b1851cecd096d2c03ee2a046e424a))

## 1.11.1 - 2026-11-30

### Fixes

- Take mmdbwriter v2 as of 2026-11-24 ([`3118303`](https://github.com/internetdata/mmdb/commit/3118303afa29e53e8ed590c95973cc387aa36e9f))

## 1.11.0 - 2026-11-23

### Features

- Print a flag error and where the help is, not every flag ([`f7aa6a5`](https://github.com/internetdata/mmdb/commit/f7aa6a56bb4041675e72c1a599082d2a1fd0a995))

## 1.10.4 - 2026-11-23

### Fixes

- completion: -h and --help print its help ([`a6de4a1`](https://github.com/internetdata/mmdb/commit/a6de4a1b64cd4747de73f74738816843fddd9375))

## 1.10.3 - 2026-11-17

### Fixes

- import: skip a leading UTF-8 byte order mark ([`da7f007`](https://github.com/internetdata/mmdb/commit/da7f007022a31f82ec1dc03650f74b5e4737ccef))

## 1.10.2 - 2026-11-16

### Fixes

- Take maxminddb-golang 2.9.1: export and diff list every network ([`5db7705`](https://github.com/internetdata/mmdb/commit/5db7705a35bfce66c708b1811a65a36451b1c529))
- Take mmdbwriter v2 as of 2026-11-13 ([`f3e1453`](https://github.com/internetdata/mmdb/commit/f3e1453eeec44849cb5d136d7a2e48d50dbd6d27))

## 1.10.1 - 2026-11-13

### Fixes

- Take pflag v1.1.0: a 32-bit build refuses an int flag it cannot hold ([`136f939`](https://github.com/internetdata/mmdb/commit/136f93926cb1be31eba6871c8ff7ace93e89b3ec))
- Build every release on Go 1.27.4 ([`d526a72`](https://github.com/internetdata/mmdb/commit/d526a726ef7fd1f47f4bdabeeea6b497163df410))

## 1.10.0 - 2026-11-09

### Features

- read: add --no-header, as export has ([`0b47a55`](https://github.com/internetdata/mmdb/commit/0b47a551c5c025b2fd224727ea3445f05776b296))

## 1.9.1 - 2026-11-09

### Fixes

- read: print each csv and tsv value under its own column ([`1799118`](https://github.com/internetdata/mmdb/commit/1799118afe70db685ed4024093df825c07104f82))

## 1.9.0 - 2026-11-02

### Features

- import --json: keep each object's own keys ([`40ffa11`](https://github.com/internetdata/mmdb/commit/40ffa11adb2a36a8de5e73c86b720745971423ed))

### Fixes

- diff: print and count each subnet change once ([`b50ed93`](https://github.com/internetdata/mmdb/commit/b50ed93bd7711b6d698daed865778b3901ccba7c))

## 1.8.1 - 2026-11-02

### Fixes

- metadata: count --data-types value by value ([`4ee0f44`](https://github.com/internetdata/mmdb/commit/4ee0f443275bce0a04b15afae1616f23069ddec9))
- Take maxminddb-golang 2.9.0 and libgo-iputil 1.1.4 ([`44d28e2`](https://github.com/internetdata/mmdb/commit/44d28e260d728dc8fba57002d48329351300a2cd))

## 1.8.0 - 2026-10-28

### Features

- read: print each record from a cache, up to 10x faster on long lists ([`4df876d`](https://github.com/internetdata/mmdb/commit/4df876d60e2ce62773e0ec66220d3b6d87ae7315))
- diff: decode each record once, and print changes sorted ([`bb05507`](https://github.com/internetdata/mmdb/commit/bb05507069956ff91a75824573c28c17f0ad5d32))

## 1.7.1 - 2026-10-26

### Fixes

- export: write -f json's range where it belongs, whatever the data holds ([`33598f0`](https://github.com/internetdata/mmdb/commit/33598f0421c068564b41dce79793316d05938152))
- Take mmdbwriter v2 as of 2026-10-19 ([`74f1e99`](https://github.com/internetdata/mmdb/commit/74f1e991c5c6611134385f7406b2798edf9eb987))

## 1.7.0 - 2026-10-21

### Features

- import: write the smallest record size that fits ([`7ab9330`](https://github.com/internetdata/mmdb/commit/7ab93300dda8921e375ec629349c8dc220a8ef2f))

### Fixes

- Build every release on Go 1.27.3 ([`bc8c7e7`](https://github.com/internetdata/mmdb/commit/bc8c7e7587b3eaae373f13f848daebce93221493))

## 1.6.1 - 2026-10-19

### Fixes

- read: keep a list's first address after a byte order mark ([`ef54520`](https://github.com/internetdata/mmdb/commit/ef54520e430afb34a697908f9517ef803307ec2b))
- Take maxminddb-golang 2.8.0, go-colorable 0.1.16 and x/sys 0.49.0 ([`6eebea3`](https://github.com/internetdata/mmdb/commit/6eebea382737f84595138b65534b513a50589b2f))

## 1.6.0 - 2026-10-15

### Features

- Add --backup, which keeps the file import or compress replaces ([`620374d`](https://github.com/internetdata/mmdb/commit/620374d12f6894813aaa411663ccd0a42fe0747a))

## 1.5.0 - 2026-10-13

### Features

- import --json: read an array, and report a bad record instead of crashing ([`6727757`](https://github.com/internetdata/mmdb/commit/67277576ba25243d974b37802e228abbbb964624))
- Take mmdbwriter v2 as of 2026-10-07: imports run up to twice as fast ([`02c54f6`](https://github.com/internetdata/mmdb/commit/02c54f694ec3d954eae942dcb84cecb2d5f89aa8))

## 1.4.0 - 2026-10-13

### Fixes

- Keep the old output whole when an import or compress fails ([`e5ef0a8`](https://github.com/internetdata/mmdb/commit/e5ef0a8c912b5e75cd954f8b0b07aa856911bed7))

## 1.3.1 - 2026-10-12

### Fixes

- Offer the options again after a flag that takes no value ([`d5684a6`](https://github.com/internetdata/mmdb/commit/d5684a6476dcb3aaea786e29a2cffadf6e5936fb))
- Build every release on Go 1.27.2, pinned in all four places ([`c844123`](https://github.com/internetdata/mmdb/commit/c8441233ab7c57c3303d1bca2b36b46595661ef9))

## 1.3.0 - 2026-10-07

### Fixes

- Exit 1 when a command fails, and when verify finds the file invalid ([`c3ad056`](https://github.com/internetdata/mmdb/commit/c3ad056f2986088ea478df73df88ab3676c6ed74))
- read: print the help when no mmdb file is named, whatever the flags ([`e817bdd`](https://github.com/internetdata/mmdb/commit/e817bdd8e46f1a303e27cdbc8b1a0a7e45aab1cc))

## 1.2.1 - 2026-10-05

### Fixes

- Take maxminddb-golang 2.7.0: verify accepts a record pointing into another ([`5aea249`](https://github.com/internetdata/mmdb/commit/5aea24941f091aae3fc8e5e643d8192bcef3710d))
- macos.sh: install the arm64 binary from a shell running under Rosetta ([`cf658d4`](https://github.com/internetdata/mmdb/commit/cf658d41ddf0988c8672c046aa40d78cee355ff9))

## 1.2.0 - 2026-10-03

### Features

- Add import --dry-run, which sizes a build without running it ([`c5717d1`](https://github.com/internetdata/mmdb/commit/c5717d18610313cc66f0753a2f0236d035271891))

## 1.1.0 - 2026-10-02

### Features

- Add compress, which shrinks a legacy mmdb file, one not written by mmdbwriter v2 ([`1b6dfc7`](https://github.com/internetdata/mmdb/commit/1b6dfc716739cbc122a0a3fab8e05df01e3f6be2))

## 1.0.1 - 2026-09-29

### Fixes

- Take pflag 1.0.10: print a flag error once, on stderr alone ([`e34d847`](https://github.com/internetdata/mmdb/commit/e34d847560798823c5e681f7372f920bee23a59d))
