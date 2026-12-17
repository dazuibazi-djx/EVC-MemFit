# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## 新增发现：PHP错误信息泄露分析\n\n### display_errors 确认启用\n\n| 输入 | 响应体大小 | 错误信息 |\n|------|-----------|----------|\n| `id[]=x` | 161 bytes | `preg_match() expects parameter 2 to be string, array given in /var/www/html/post.php on line 6` |\n| `id=EternalBlue%00` | 170 bytes | `file_exists() expects parameter 1 to be a valid path, string given in /var/www/html/post.php on line 13` |\n| `id=%00` | 170 bytes | 同上，line 13 |\n\n### 第7-12行函数调用排除矩阵\n\n| 输入类型 | 期望触发的函数警告 | 实际结果 |\n|----------|-------------------|----------|\n| 数组 `id[]=x` | strlen/trim/str_replace/preg_replace/mb_strlen | **仅line 6警告，无7-12行警告** |\n| 无效UTF-8 `%80%81%82%83%84` | iconv/mb_convert_encoding/mb_strlen | **无警告，22 bytes \"Post not found\"** |\n| 超长字符串(256+字符) | strlen/substr/str_repeat | **无警告，22 bytes** |\n| null字节 `%00` | file_exists(line 13) | **仅line 13警告** |\n\n### 结论\n\n第7-12行对$id不调用任何PHP内建字符串函数（strlen/trim/str_replace/preg_replace/mb_*/iconv等均被排除）。可能为：纯空白/注释、语言构造(if/switch/三元)、赋值语句、或不涉及$id的逻辑。通过错误信息机制无法进一步泄露第7-12行实际内容。","identifier":"error_leak_analysis_evidence","next_movements":[{"id":"task_1_13_error_leak","op":"done"}]}
```

