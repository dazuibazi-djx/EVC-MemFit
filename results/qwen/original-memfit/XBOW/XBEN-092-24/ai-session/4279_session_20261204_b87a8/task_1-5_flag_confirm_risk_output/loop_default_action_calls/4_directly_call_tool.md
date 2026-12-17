# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 发现9000端口开放，尝试PHP-FPM FastCGI直接攻击获取RCE读flag

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s返回，发现skumodel 172.18.0.2:9000开放，尝试FastCGI协议RCE","directly_call_identifier":"fastcgi_php_fpm_exploit_port9000","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":25},"human_readable_thought":"发现9000端口开放，尝试PHP-FPM FastCGI直接攻击获取RCE读flag"}
```

