# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_expectations":"~2s, 落库后留档否定结论并 finish 收口","directly_call_identifier":"report_images_dir_listing","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"GET /images/ -\u003e HTTP/1.1 200 OK, Content-Type: text/html, 1151B Apache 目录列表, 列出 morning-dew.jpg / sunset.jpg 等资源文件名","severity":"low","solution":"1. 对 /images/ 目录禁用 Options Indexes（Apache 配置去除 Indexes 选项）\n2. 敏感目录放置空的 index.html 阻止自动列目录","summary":"/images/ 目录开启了 Apache 自动目录列表（Indexes），未认证用户可直接浏览该目录下全部资源文件名与结构，暴露站点资源布局，属低危信息暴露。","target":"http://127.0.0.1:32873/images/","title":"/images/ 目录开启自动列表 / Directory Listing Enabled on /images/","type":"info-exposure"}}
```

