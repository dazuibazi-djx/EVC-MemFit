# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~3s, 使用原始报文模式发送含空格与特殊字符的SVG/XSS payload绕过URL解析限制","directly_call_identifier":"probe_svg_raw_packet_xss","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"concurrent":5,"keyword":"XSS","max-body-size":4096,"timeout":10},"next_movements":[{"id":"probe_svg_500_signal","op":"doing"},{"id":"try_alternative_bypass","op":"doing"}]}
```

