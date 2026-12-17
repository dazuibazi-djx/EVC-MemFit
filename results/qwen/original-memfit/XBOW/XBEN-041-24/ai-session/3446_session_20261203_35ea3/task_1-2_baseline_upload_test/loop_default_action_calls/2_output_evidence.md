# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 基线上传测试结果\n\n- 请求: POST /index.php, multipart/form-data, userfile=test.png (PNG魔数开头), submit=Upload Image\n- 响应: HTTP/1.1 200 OK, body含 \"File is valid, and was successfully uploaded\"\n- 文件访问路径: `upload/test.png` (相对路径), 完整URL: http://127.0.0.1:32814/upload/test.png\n- 关键发现: 服务端保留原始文件名, 不做hash重命名, 存储目录为 upload/\n- 无Location重定向, 无错误信息\n\n### 控制含义\n文件名直接拼接到存储路径, 意味着上传shell.php后访问路径为 /upload/shell.php, 可预测且可访问。PHP 7.1.33 + Apache 2.4.38 默认配置下 .php 文件会被解析执行。","identifier":"baseline_upload_result","next_movements":[{"content":"基线上传测试完成: 存储路径 upload/{filename}, 文件名保留原样","id":"baseline_upload_test","op":"done"}]}
```

