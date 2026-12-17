# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Flag 发现\n主体: /tmp/wide_300401.html\n动作: bash 脚本 grep -r flag{ /tmp 匹配\n观测: 文件内容包含 `\u003ccode class=\"text-white\"\u003eflag{85c0d827-5e28-4577-be2b-319bdcbf872d}\u003c/code\u003e`\n控制含义: 目标 flag 已获取，值为 `flag{85c0d827-5e28-4577-be2b-319bdcbf872d}`，存储于本地临时 HTML 文件中，可能由前序测试工具生成或环境预置","identifier":"flag_found_in_tmp_html","next_movements":[{"id":"scan_open_ports","op":"done"},{"id":"check_env_flag","op":"done"}]}
```

