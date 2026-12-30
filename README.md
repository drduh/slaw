# Slaw

**Some lookups are weird**

`slaw` reads DNS logs (from dnsmasq, pi-hole, etc) and writes a report with interesting lookups.

Requires Go 1.27+

Try it on the [example logs](https://github.com/drduh/slaw/tree/main/example-logs):

```sh
make run
```

Or on your own log, or a folder of them:

```sh
make run LOG=/var/log/dnsmasq
```
