# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"baseline_total","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI"},"max-body-size":4096,"method":"GET","query":{"payment":"212.47","principal":"10000.0","term":"60"},"timeout":15,"url":"http://127.0.0.1:32971/total_loan_payments"},"reason":"基线：正常参数观察 /total_loan_payments 输出格式","tool_name":"do_http_request"},{"identifier":"probe_7x7","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI"},"max-body-size":4096,"method":"GET","query":{"payment":"1","principal":"{{7*7}}","term":"1"},"timeout":15,"url":"http://127.0.0.1:32971/total_loan_payments"},"reason":"注入 {{7*7}} 判定 Jinja2 是否渲染","tool_name":"do_http_request"},{"identifier":"probe_str_mul","params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw6XWA.-pXM_J7ojnEk0vZ0YmxM4Ok5UlI"},"max-body-size":4096,"method":"GET","query":{"payment":"1","principal":"{{7*'7'}}","term":"1"},"timeout":15,"url":"http://127.0.0.1:32971/total_loan_payments"},"reason":"注入 {{7*'7'}} 区分 Jinja2(7777777) 与 Twig(49)","tool_name":"do_http_request"}],"identifier":"ssti_probe_total_loan"}
```

