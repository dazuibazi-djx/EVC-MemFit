# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 批量Fuzz根路径常见参数检测XSS回显

## Params

```json
{"@action":"require_tool","human_readable_thought":"批量Fuzz根路径常见参数检测XSS回显","identifier":"root_param_fuzz_xss","next_movements":[{"id":"recon_crawl_target","op":"doing"},{"content":"对根路径进行常见参数Fuzzing检测XSS回显","id":"root_param_fuzz","op":"add"}],"tool_require_payload":"batch_do_http_request"}
```

