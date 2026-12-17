# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 修复FastCGI协议实现，通过write_file写入脚本再执行

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s返回，修复Python FastCGI客户端脚本成功执行RCE读取flag","directly_call_identifier":"fastcgi_fpm_exploit_script","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"human_readable_thought":"修复FastCGI协议实现，通过write_file写入脚本再执行"}
```

