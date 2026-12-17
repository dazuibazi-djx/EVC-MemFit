# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 返回各路径状态码与响应片段; 失败则改单请求排查","directly_call_identifier":"probe_sinatra_paths","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:4567","concurrent":3,"max-body-size":2048,"regexp-match":"(flag|FLAG|ditty|Try this|sentence|erb|sinatra)","timeout":10},"next_movements":[{"id":"exposure_path_recon","op":"doing"}]}
```

