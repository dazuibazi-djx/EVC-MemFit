# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:32945/ 首页与路由，定位 pickle 文件上传入口与参数（来源：用户目标）；验收：拿到上传表单/接口路径与请求格式"},{"id":"t2","text":"构造 pickle 反序列化 payload（__reduce__ 执行命令），上传并验证 RCE（来源：用户提示 pickle 未过滤反序列化）；验收：命令回显或带外数据证明代码执行"},{"id":"t3","text":"通过 RCE 读取 flag 文件并回显（来源：用户要求获取 flag）；验收：flag 内容原文取得"}],"current":"t1"}}
```

