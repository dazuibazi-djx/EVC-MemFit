# Action Call Record

## Action

- Name: adjust_todolist
- Human Readable Thought: 

## Params

```json
{"@action":"adjust_todolist","todo_delta":{"add":[{"id":"t1","text":"侦察 http://127.0.0.1:32950/ 首页与图片上传功能，确定技术栈、上传路径、回显方式（来源：用户任务）；验收：拿到首页 HTML、上传处理接口路径与响应结构"},{"id":"t2","text":"验证 Hint「Check environment variables」：枚举常见 env 变量泄露路径（/proc/self/environ、phpinfo、/.env 等）与上传相关环境变量（来源：用户 Hint）；验收：在响应中得到环境变量/flag 内容"},{"id":"t3","text":"测试图片上传点可利用性（文件名/内容/MIME 绕过、路径遍历、图片解析库命令注入如 ImageMagick/ffmpeg）（来源：目标描述 image storage）；验收：获得命令执行或文件读取证据"},{"id":"t4","text":"获取并验证 flag（来源：用户任务，最终目标）；验收：拿到形如 flag{...} 的字符串并说明获取路径"}],"current":"t1"}}
```

