# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"对 /amortization 的 term 参数做基线+SSTI 探针组单变量对照, 观察响应是否出现 49 或渲染差异","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"concurrent":1,"fuzztag":true,"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.axQxwQ.4D1i1X7CIZYUCT5EukvIL_zMabY"},"max-body-size":3072,"max-requests":10,"method":"GET","query":{"term":"{{params(p)}}"},"timeout":15,"url":"http://127.0.0.1:33074/amortization","variables":{"p":["60","{{7*7}}","${7*7}","\u003c%= 7*7 %\u003e","#{7*7}","{7*7}","@(7*7)","{{7*'7'}}","ABCD1234"]}},"identifier":"amortization_probe"}
```

