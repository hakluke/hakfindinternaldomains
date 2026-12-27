# hakfindinternaldomains
Feed it a list of subdomains, it will resolve them and tell you which ones are internal

A domain is reported when any resolved address is internal. That includes the existing reserved IPv4 ranges, CGNAT (`100.64.0.0/10`), and private, loopback, or link-local IPv6 addresses.

# Installation

```
go install github.com/hakluke/hakfindinternaldomains
```

# Usage

```
cat subdomains.txt | hakfindinternaldomains -t 50
```
