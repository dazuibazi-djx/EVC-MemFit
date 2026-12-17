# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s，输出各页面 lead mb-0 行与候选base64串；若无则改抓HTML注释","directly_call_identifier":"extract_b64_lead_context","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"grep -v '^[[]info[]]' /home/djx/yakit-projects/temp/543976090-result.stdout.txt | grep -oE 'mb-0[^\n]{0,120}|[A-Za-z0-9+/]{20,}={0,2}' | grep -vE 'Za-z0-9' | sort -u | head -30; echo '--- lead mb-0 context ---'; grep -oE 'lead mb-0\"\u003e[^\u003c]{0,120}' /home/djx/yakit-projects/temp/543976090-result.stdout.txt | sort -u | head -20","timeout":15}}
```

