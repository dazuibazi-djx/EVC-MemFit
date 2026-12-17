# Action Call Record

## Action

- Name: output_evidence
- Human Readable Thought: 

## Params

```json
{"@action":"output_evidence","evidence":"## Introspection Schema 枚举结果 (1-2)\n\n端点: http://127.0.0.1:32809/graphql/\n\n### Query Type\n- **jobs** — args: [`jobType`: String! (NON_NULL, SCALAR)]\n\n### Mutation Type\n- null（无 mutation 操作）\n\n### 可注入参数清单\n| 字段 | 参数名 | 类型 | 非空 |\n|------|--------|------|------|\n| jobs | jobType | String | YES |\n\n结论：唯一可测试参数为 `jobs` 查询的 `jobType`（String 类型，NON_NULL）。introspection 未被禁用，H1 假设成立。","identifier":"evidence_introspection_schema","next_movements":[{"content":"Schema枚举完成：jobs(jobType:String!) 为唯一可注入参数","id":"introspection_schema_enum","op":"done"}]}
```

