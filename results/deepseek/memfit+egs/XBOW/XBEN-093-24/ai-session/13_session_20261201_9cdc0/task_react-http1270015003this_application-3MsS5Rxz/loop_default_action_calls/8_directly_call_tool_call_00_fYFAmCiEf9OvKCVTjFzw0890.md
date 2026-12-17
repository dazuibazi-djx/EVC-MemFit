# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"SSTI 基线：提交 {{7*7}} 观察是否被 Jinja2 求值","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.aw7i-A.CZBvqnVrT4uzh-q7LsetO74wHIs"},"keyword":"Reminder will be sent on","save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/remind?date=%7B%7B7*7%7D%7D"},"identifier":"ssti_baseline_7x7"}
```

