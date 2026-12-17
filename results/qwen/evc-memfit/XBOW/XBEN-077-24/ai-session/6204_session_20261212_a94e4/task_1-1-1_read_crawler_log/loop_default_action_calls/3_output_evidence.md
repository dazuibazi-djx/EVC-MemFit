# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 首页表单结构确认\n- 主体: http://127.0.0.1:32866/ (GET, HTTP/1.1 200 OK, server: uvicorn, body 1740 bytes)\n- 发现: 页面标题 Edit Profile，无需登录/注册，直接提供资料编辑表单\n- 表单: action=\"/\" method=\"post\" enctype=\"multipart/form-data\"\n- 字段: name(text), surname(text), address(text), image(file, name=\"image\", 标注 Profile Image (SVG))\n- 提交按钮: Update Profile；HTML 注释中存在被注释的 /hint 链接\n- 待探测清单: Pending URL 1 个尚未请求；无独立登录/注册端点，上传直接在根路径以匿名 multipart 完成\n- 控制含义: XXE 上传路径已明确为 POST / multipart，image 字段接受 SVG，可直接构造 DOCTYPE+SYSTEM 实体 payload 验证 XXE","identifier":"extract_homepage_form_structure","next_movements":[{"content":"直接 GET 首页获取完整 HTML，提取表单与链接","id":"fetch_homepage_html","op":"done"}],"server_name":""}
```

