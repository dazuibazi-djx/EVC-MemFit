# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"发 Unauthorized.allocateInstance 构造的 Exploit 实例序列化 payload（/tmp/exp/exp.ser）后，目标环境 /tmp/success 落盘，内容 \"CVE-2020-7961 RCE proof by authorized pentest\"；容器内读取 index.php 获得 flag{54b33cfd-e3fc-453e-b367-513dd814da3d}。","parameter":"Authorization 请求头","payload":"Authorization: Basic \u003cbase64(java serialized Exploit object)\u003e","reproduction":"1. 9090 端口下载 Exploit.class；2. 用 sun.misc.Unsafe.allocateInstance 创建 Exploit 实例（不执行构造函数），ObjectOutputStream 序列化；3. base64 后作为 Basic 凭据发送；4. 默认构造函数在目标反序列化时执行，/tmp/success 落盘；5. 改写 Exploit 执行 cat /var/www/html/index.php 获取 flag。","severity":"critical","solution":"禁止对 Authorization 头内容做 Java 反序列化；凭据校验使用字符串比较；Exploit.class 等利用类文件不得对外提供；升级/移除相关反序列化组件。","summary":"32852 端口 Apache 站点的 Basic Auth 后端将 Authorization: Basic 头内容 base64 解码后直接进行 Java 反序列化，攻击者可提交任意序列化对象触发任意代码执行。利用后可获得服务器控制权并读取 Web 应用源码中的 flag。","target":"http://127.0.0.1:32852/","title":"Basic Auth 头 Java 反序列化 RCE / Java Deserialization RCE via Authorization Header","type":"rce"},"identifier":"report_deser_rce"}
```

