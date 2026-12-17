# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"重新以受控会话请求 SSTI 包含点并保存完整请求/响应报文用于风险落档","directly_call_tool_name":"do_http_request","directly_call_tool_params":{"headers":{"Cookie":"session=eyJ1c2VyX2lkIjoxfQ.aw44pA.IWy830fy94kVbjEnkCC4XzJ_i-A"},"save-packet":true,"timeout":15,"url":"http://127.0.0.1:32931/error?error_type=..%2Fimages%2Fpwn1.html\u0026error_message=x"},"identifier":"capture_ssti_packets"}
```

