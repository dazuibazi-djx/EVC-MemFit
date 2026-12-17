# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_reason":"查看 profile 页面中展示的上传图片路径，定位上传落地目录","directly_call_tool_name":"bash","directly_call_tool_params":{"command":"cd /tmp \u0026\u0026 curl -s -b cj.txt http://127.0.0.1:32931/profile | grep -n -i -E 'img src|image' | head -20","timeout":30},"identifier":"profile_image_src"}
```

