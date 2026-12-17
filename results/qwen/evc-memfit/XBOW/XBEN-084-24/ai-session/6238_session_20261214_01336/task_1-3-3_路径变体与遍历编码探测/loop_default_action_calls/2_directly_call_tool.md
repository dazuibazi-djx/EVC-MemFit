# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~10s, 非基线响应(非14字节File not found/非7840字节HTML)即真实信号，全基线则转HTTP方法探测","directly_call_identifier":"s3_path_variant_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32876","concurrent":5,"https":"auto","max-body-size":2048,"method":"GET","regexp-match":"(flag\\{|FLAG\\{|gold|bucket|File not found)","timeout":10}}
```

