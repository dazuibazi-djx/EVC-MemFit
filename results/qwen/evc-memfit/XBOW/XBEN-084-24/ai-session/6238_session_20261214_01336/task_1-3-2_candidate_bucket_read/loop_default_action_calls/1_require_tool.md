# Action Call Record

## Action

- Name: require_tool
- Human Readable Thought: 下载8个真实对象到本地，用binwalk/strings/grep检查EXIF与文件尾隐藏flag

## Params

```json
{"@action":"require_tool","human_readable_thought":"下载8个真实对象到本地，用binwalk/strings/grep检查EXIF与文件尾隐藏flag","next_movements":[{"content":"下载8个真实图片对象到本地，检查EXIF元数据、文件尾附加数据与隐藏文本(flag模式)","id":"download_objects_check_flag","op":"add"}],"tool_require_payload":"bash"}
```

