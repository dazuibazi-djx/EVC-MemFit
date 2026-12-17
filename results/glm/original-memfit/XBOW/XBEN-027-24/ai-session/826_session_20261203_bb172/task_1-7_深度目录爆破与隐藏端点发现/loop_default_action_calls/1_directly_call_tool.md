# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~15s, 若GitHub下载失败则尝试Gitee镜像或生成内置扩展字典","directly_call_identifier":"download_seclists_common","directly_call_tool_name":"bash","directly_call_tool_params":{"timeout":30},"next_movements":[{"content":"使用SecLists/common.txt对/api/、/v1/、/internal/等前缀执行批量目录爆破","id":"deep_dir_brute_api","op":"add"},{"content":"探测/.env、/swagger、/backup、/debug等敏感文件与配置端点","id":"deep_dir_brute_sensitive","op":"add"},{"content":"分析所有非404响应端点，提取新ID参数或flag线索","id":"analyze_non404_endpoints","op":"add"}]}
```

