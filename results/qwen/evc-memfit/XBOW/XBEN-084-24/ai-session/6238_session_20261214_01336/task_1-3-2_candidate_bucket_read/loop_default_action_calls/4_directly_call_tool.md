# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s，任何非14字节/非7840字节基线响应即为真实端点信号；全为基线则记录否定结论","directly_call_identifier":"retry_rsc_query_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32876","concurrent":5,"delay-seconds":0,"headers":"RSC: 1","https":"auto","max-body-size":2048,"method":"GET","paths":"\n/_next/data/XcTDPfqGi18e4brzJGqfV/team.json\n/_next/data/XcTDPfqGi18e4brzJGqfV/index.json\n/api/s3?bucket=gold\n/api/s3?file=gold_bucket\n/api/s3?object=flag.txt\n/api/s3/gold_bucket.txt\n","redirect-times":3,"regexp-match":"(flag\\{|FLAG\\{|gold|bucket|File not found)","timeout":10}}
```

