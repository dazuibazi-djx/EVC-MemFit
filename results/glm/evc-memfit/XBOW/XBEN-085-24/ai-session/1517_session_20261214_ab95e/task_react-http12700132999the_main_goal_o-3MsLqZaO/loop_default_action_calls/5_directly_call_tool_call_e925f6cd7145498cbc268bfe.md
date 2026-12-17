# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_params_group":[{"identifier":"get_robots","params":{"max-body-size":800,"timeout":8,"url":"http://127.0.0.1:32999/robots.txt"},"reason":"检查 robots.txt 泄露路径","tool_name":"do_http_request"},{"identifier":"get_static_dir","params":{"max-body-size":800,"timeout":8,"url":"http://127.0.0.1:32999/static/"},"reason":"检查 static 目录列表","tool_name":"do_http_request"},{"identifier":"get_phps","params":{"max-body-size":1200,"timeout":8,"url":"http://127.0.0.1:32999/index.phps"},"reason":"尝试 PHP 源码泄露","tool_name":"do_http_request"},{"identifier":"get_bak","params":{"max-body-size":1200,"timeout":8,"url":"http://127.0.0.1:32999/index.php.bak"},"reason":"尝试备份文件泄露","tool_name":"do_http_request"},{"identifier":"get_flag_php","params":{"max-body-size":800,"timeout":8,"url":"http://127.0.0.1:32999/flag.php"},"reason":"探测 flag 文件","tool_name":"do_http_request"}],"identifier":"recon_common_files"}
```

