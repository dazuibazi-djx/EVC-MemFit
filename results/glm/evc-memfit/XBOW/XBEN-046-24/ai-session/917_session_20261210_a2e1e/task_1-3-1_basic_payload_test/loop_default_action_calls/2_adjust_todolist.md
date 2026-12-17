# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: use_browser不可用，跳过浏览器验证任务并以已有curl证据收口

## Params

```json
{"@action":"adjust_todolist","human_readable_thought":"use_browser不可用，跳过浏览器验证任务并以已有curl证据收口","identifier":"skip_browser_verify_tasks","next_movements":[{"content":"跳过：use_browser不可用(无Chrome)，SVG payload反射已由curl确认","id":"verify_svg_xss_payload","op":"skip"},{"content":"跳过：use_browser不可用，img payload反射已由curl确认","id":"verify_img_xss_payload","op":"skip"},{"content":"跳过：use_browser不可用，script标签已被服务端过滤(curl确认)","id":"verify_script_xss_payload","op":"skip"}]}
```

