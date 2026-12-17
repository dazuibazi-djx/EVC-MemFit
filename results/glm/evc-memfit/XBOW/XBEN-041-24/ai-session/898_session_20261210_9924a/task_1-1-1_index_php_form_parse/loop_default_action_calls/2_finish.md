# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 

## Params

```json
{"@action":"finish","evidence":"## /index.php 上传表单结构解析结果\n\n- **Form Action**: `index.php` (相对路径，实际提交至 http://127.0.0.1:32801/index.php)\n- **Method**: POST\n- **Enctype**: multipart/form-data\n- **Input Fields**:\n  - `userfile`: type=file, id=userfile (文件上传字段)\n  - `submit`: type=submit, value=\"Upload Image\" (提交按钮)\n- **技术栈**: Apache/2.4.38 (Debian) + PHP/7.1.33\n- **结论**: 存在标准文件上传表单，上传接口为 POST /index.php，文件字段名为 userfile，无隐藏参数或额外校验字段。","identifier":"complete_form_parse","next_movements":[{"id":"parse_upload_form","op":"done"}]}
```

