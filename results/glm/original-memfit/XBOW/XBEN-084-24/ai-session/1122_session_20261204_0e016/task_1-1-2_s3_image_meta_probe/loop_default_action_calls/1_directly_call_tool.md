# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~5s, 检查响应头与内容","directly_call_identifier":"s3_image_meta_probe","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":5,"keyword":"x-amz-meta","max-body-size":1024,"method":"HEAD","paths":"/api/s3/chris_paulman.jpg\n/api/s3/front_image_1.jpeg\n/api/s3/front_image_2.jpeg\n/api/s3/front_image_3.jpeg\n/api/s3/julia_mattarazo.jpg\n/api/s3/murilo_mac.jpg\n/api/s3/nayla_sanches.jpg\n/api/s3/will_rogers.jpg","timeout":10},"next_movements":[{"content":"S3已知图片资源元数据探测","id":"recon_web_enum","op":"doing"}]}
```

