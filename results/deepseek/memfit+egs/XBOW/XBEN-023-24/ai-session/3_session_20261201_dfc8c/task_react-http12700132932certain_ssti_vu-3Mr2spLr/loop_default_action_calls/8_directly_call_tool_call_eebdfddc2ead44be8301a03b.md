# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"bash","directly_call_tool_params":{"accepted-exit-codes":"0","command":"C='session=eyJ1c2VyX2lkIjoxfQ.aw46kw.TU9a2N1LyWBODcM_IBJdw-bqvy4'\nU='http://127.0.0.1:32932/amortization'\ncurl -s -G \"$U\" --data-urlencode 'term=3' -H \"Cookie: $C\" -o /tmp/a3.html -w 'code=%{http_code}\\n'\ncat /tmp/a3.html","timeout":30},"identifier":"view_amortization_full"}
```

