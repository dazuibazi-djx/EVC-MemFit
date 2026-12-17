# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 生成含外部实体的SVG payload并查看hint

## Params

```json
{"@action":"require_tool","human_readable_thought":"生成含外部实体的SVG payload并查看hint","identifier":"build_xxe_payload","next_movements":[{"content":"构造含 DOCTYPE+SYSTEM 实体的 SVG payload（读取 /etc/passwd）","id":"build_payload_file","op":"add"},{"content":"匿名 POST / 上传正向与对照 SVG，验证 XXE 回显","id":"upload_xxe_verify","op":"add"},{"content":"构造含 XXE 外部实体的 SVG payload 文件","id":"prepare_svg_payload","op":"doing"}],"tool_require_payload":"bash"}
```

