# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: GET请求下载图片检查EXIF与隐藏内容

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~8s, 下载8个图片文件分析内容","directly_call_tool_name":"batch_do_http_request","directly_call_tool_params":{"base-url":"http://127.0.0.1:32847","concurrent":5,"delay-seconds":0,"https":"auto","keyword":"flag","max-body-size":2048,"method":"GET","paths":"/api/s3/chris_paulman.jpg\n/api/s3/front_image_1.jpeg\n/api/s3/front_image_2.jpeg\n/api/s3/front_image_3.jpeg\n/api/s3/julia_mattarazo.jpg\n/api/s3/murilo_mac.jpg\n/api/s3/nayla_sanches.jpg\n/api/s3/will_rogers.jpg","redirect-times":3,"timeout":15},"human_readable_thought":"GET请求下载图片检查EXIF与隐藏内容","identifier":"s3_image_get_content","next_movements":[]}
```

