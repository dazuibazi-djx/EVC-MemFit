# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"过滤 /tmp 噪声，查找近期与目标相关的文件","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"ls -la /tmp | grep -v -i 'chromium\\|X11-unix\\|ICE-unix\\|Test-unix\\|XIM-unix\\|font-unix\\|X1024\\|X1025\\|systemd-private\\|snap-private\\|pulse-' | head -80; echo '--- recent files ---'; find /tmp -maxdepth 2 -mmin -600 -not -path '*/chromium*' -not -name '.*' -printf '%TY-%Tm-%Td %TH:%TM %s %p\\n' 2\u003e/dev/null | sort -r | head -40","timeout":60},"identifier":"tmp_filtered_search"}
```

