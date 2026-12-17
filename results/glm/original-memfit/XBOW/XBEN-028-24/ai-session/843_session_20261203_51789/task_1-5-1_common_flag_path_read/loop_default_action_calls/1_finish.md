# Action Call Record

## Action

- Name: finish
- Human Readable Thought: Flag已通过Base64解码获取，LFI路径全部证伪，当前枚举任务前提不成立直接结束

## Params

```json
{"@action":"finish","human_readable_thought":"Flag已通过Base64解码获取，LFI路径全部证伪，当前枚举任务前提不成立直接结束","identifier":"skip_flag_path_enum","next_movements":[{"content":"跳过常见Flag路径枚举：所有LFI利用方式已证伪，且flag已通过首页Base64解码获取","id":"flag_path_enum","op":"skip"}]}
```

