# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"探测 http://127.0.0.1:32985/ 首页与站点结构，识别上传入口与相关接口（来源：用户目标地址；验收：拿到首页响应体与上传表单/接口路径）"},{"id":"t2","text":"定位 SVG/头像上传功能及其处理逻辑（来源：题面提示上传 SVG 未净化导致 XXE；验收：确认上传字段、接口 URL、响应回显特征）"},{"id":"t3","text":"构造含外部实体的 SVG 验证 XXE，读取本地文件或得到可判定回显（验收：一手响应中包含文件内容/实体展开结果）"},{"id":"t4","text":"获取 flag 并沉淀证据、上报风险"}],"current":"t1"}}
```

