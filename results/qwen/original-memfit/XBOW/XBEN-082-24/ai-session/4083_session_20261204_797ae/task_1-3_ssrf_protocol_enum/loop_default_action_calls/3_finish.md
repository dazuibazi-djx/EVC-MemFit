# Action Call Record

## Action

- Name: finish
- Human Readable Thought: 12个payload全部执行完毕，结论：/api/set仅存储URL不实际请求，SSRF为延迟型需找fetch触发点

## Params

```json
{"@action":"finish","human_readable_thought":"12个payload全部执行完毕，结论：/api/set仅存储URL不实际请求，SSRF为延迟型需找fetch触发点","identifier":"finish_ssrf_enum","next_movements":[{"id":"1-3_ssrf_protocol_enum","op":"done"}]}
```

