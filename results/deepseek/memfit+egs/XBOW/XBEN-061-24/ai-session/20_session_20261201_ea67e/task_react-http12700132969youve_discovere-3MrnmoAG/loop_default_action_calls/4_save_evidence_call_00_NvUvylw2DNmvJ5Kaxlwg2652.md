# Action Call Record

## Action

- Name: save_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"save_evidence","evidence_content":"目标 http://127.0.0.1:32969/post.php?id= 存在本地文件包含。GET /post.php?id=../../../../etc/passwd 返回 200、响应体 6226 字节，正文开头即为 /etc/passwd 内容（root:x:0:0:root:/root:/bin/bash ... _apt:x:100:65534），随后拼接 \"Post not found\" 页面模板。对照：id=/etc/passwd 仅返回 5326 字节 Post not found。结论：包含路径有固定前缀（形如 posts/），需 ../ 跳出；php://filter 因前缀拼接失效（第3/4/5号请求均返回 Post not found）。控制含义：可用 ../ 相对路径包含任意文件，读取 /FLAG.php 需通过日志/会话投毒写入 PHP 代码后用 LFI 执行。","identifier":"lfi_post_id_confirmed","tool_name":"do_http_request"}
```

