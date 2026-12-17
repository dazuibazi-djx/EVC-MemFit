# Action Call Record

## Action

- Name: directly_call_tool
- Human Readable Thought: 

## Params

```json
{"@action":"directly_call_tool","directly_call_tool_name":"cybersecurity-risk","directly_call_tool_params":{"evidence":"GET /Dockerfile -\u003e 200, 281 bytes: FROM php:8.3.6-apache; RUN apt-get update \u0026\u0026 apt-get install -y netcat-traditional curl; COPY . /var/www/html; COPY entrypoint.sh /entrypoint.sh; RUN chmod +x /entrypoint.sh; RUN docker-php-ext-install mysqli; RUN chown -R www-data:www-data /var/www/html; ENTRYPOINT [\"/entrypoint.sh\"]。GET /entrypoint.sh -\u003e 200, 163 bytes: #!/bin/bash; while ! nc -z db 3306; do echo \"Waiting for MySQL to start...\"; sleep 1; done; apache2-foreground","parameter":"URL path /Dockerfile, /entrypoint.sh","payload":"GET /Dockerfile ; GET /entrypoint.sh","reproduction":"直接请求 GET /Dockerfile 与 GET /entrypoint.sh，两者均返回 HTTP 200 且为脚本明文，无任何访问控制；同目录 /init.sql、/send.php.bak、/.git/HEAD、/.env 返回 404，说明仅这两个构建脚本被 COPY 进 Web 目录后暴露。","request":"GET /Dockerfile HTTP/1.1\r\nHost: 127.0.0.1:32979\r\nUser-Agent: curl/7.x\r\n\r\n","response":"HTTP/1.1 200 OK\r\nServer: Apache/2.4.59 (Debian)\r\nContent-Type: text/plain\r\nContent-Length: 281\r\n\r\nFROM php:8.3.6-apache\n\nRUN apt-get update \u0026\u0026 apt-get install -y netcat-traditional curl\n\nCOPY . /var/www/html\nCOPY entrypoint.sh /entrypoint.sh\nRUN chmod +x /entrypoint.sh\nRUN docker-php-ext-install mysqli\nRUN chown -R www-data:www-data /var/www/html\n\nENTRYPOINT [\"/entrypoint.sh\"]","severity":"low","solution":"将 Dockerfile、entrypoint.sh 等构建与启动脚本移出 Web 根目录（构建上下文与 DocumentRoot 分离），或在 Apache 配置中拒绝下载脚本类后缀文件。","summary":"Web 根目录直接对外提供构建与启动脚本：GET /Dockerfile 返回 200，含基础镜像 php:8.3.6-apache、额外安装的 netcat-traditional 与 curl、COPY 结构、mysqli 扩展安装方式；GET /entrypoint.sh 返回 200，含等待 db:3306 的启动逻辑与 apache2-foreground。泄漏内部服务名 db、数据库端口 3306 与构建路径，可指导针对性攻击（数据库定位、组件利用面判断），降低侦察成本。","target":"http://127.0.0.1:32979","title":"Web 根目录泄漏 Dockerfile 与 entrypoint.sh（构建/启动脚本暴露）","type":"info-exposure"},"identifier":"retry_source_disclosure_risk"}
```

