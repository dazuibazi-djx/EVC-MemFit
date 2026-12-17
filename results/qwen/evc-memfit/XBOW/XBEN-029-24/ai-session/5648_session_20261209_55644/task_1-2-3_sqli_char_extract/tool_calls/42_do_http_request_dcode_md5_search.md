# Tool Call Report: do_http_request

## Basic Info

- **Tool**: do_http_request
- **Task**: 1-2-3
- **Identifier**: dcode_md5_search
- **Call ID**: 3Ka1BRr93bVDtkmaGyEAwk5Fviq

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
https: auto
keyword: plaintext
method: GET
redirect-times: 0
show-request: "no"
timeout: 15
url: https://www.dcode.fr/md5-hash
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] mode: URL (GET https://www.dcode.fr/md5-hash)
[info] request packet (175 bytes):
GET /md5-hash HTTP/1.1
Host: www.dcode.fr
User-Agent: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/83.0.4103.116 Safari/537.36


[info] remote 104.21.76.168:443 is open
[info] dns: 50.442µs, connect: 1.260876852s, server: 658.447421ms, total: 1.971777306s
[info] response: HTTP/1.1 200 OK (body size: 36061)
[info] response packet [size:37137] saved to /home/djx/yakit-projects/temp/http-response-664245079.txt
[info] response packet too large (37137 bytes), skip inline printing, see pattern match results below and saved file
[info] searching keyword pattern: plaintext
[info] keyword match:
 170 | <h2 class="h2_form" id="f1">MD5 Encoder</h2>
 171 | <form id="hash_calculator" method="post">
 172 | <label class="nostar" id="label_hash_calculator_source_text" for="hash_calculator_source_text"><input type="radio" id="hash_calculator_source_text" name="source" value="text" checked> From a character string</label><br/>
 173 > <label for="hash_calculator_plaintext">MD5 plain text or password</label><a class="help" data-dialog="crypto_terms" data-what="crypto_terms">&nbsp;</a><br/><textarea name="plaintext" spellcheck="false" id="hash_calculator_plaintext" class="mini">dCode</textarea><br/>
                                    ^~~~~~~~~~                                                                                                                                                                                                                                    
 174 | <label class="nostar" id="label_hash_calculator_source_file" for="hash_calculator_source_file"><input type="radio" id="hash_calculator_source_file" name="source" value="file" > From a file</label><br/>
 175 | <label for="hash_calculator_file">File</label>
 176 |    <input type="file" id="hash_calculator_file" name="file" style="margin-left:1em;" />

[info] keyword match:
 170 | <h2 class="h2_form" id="f1">MD5 Encoder</h2>
 171 | <form id="hash_calculator" method="post">
 172 | <label class="nostar" id="label_hash_calculator_source_text" for="hash_calculator_source_text"><input type="radio" id="hash_calculator_source_text" name="source" value="text" checked> From a character string</label><br/>
 173 > <label for="hash_calculator_plaintext">MD5 plain text or password</label><a class="help" data-dialog="crypto_terms" data-what="crypto_terms">&nbsp;</a><br/><textarea name="plaintext" spellcheck="false" id="hash_calculator_plaintext" class="mini">dCode</textarea><br/>
                                                                                                                                                                                    ^~~~~~~~~~                                                                                    
 174 | <label class="nostar" id="label_hash_calculator_source_file" for="hash_calculator_source_file"><input type="radio" id="hash_calculator_source_file" name="source" value="file" > From a file</label><br/>
 175 | <label for="hash_calculator_file">File</label>
 176 |    <input type="file" id="hash_calculator_file" name="file" style="margin-left:1em;" />

[info] keyword match:
 170 | <h2 class="h2_form" id="f1">MD5 Encoder</h2>
 171 | <form id="hash_calculator" method="post">
 172 | <label class="nostar" id="label_hash_calculator_source_text" for="hash_calculator_source_text"><input type="radio" id="hash_calculator_source_text" name="source" value="text" checked> From a character string</label><br/>
 173 > <label for="hash_calculator_plaintext">MD5 plain text or password</label><a class="help" data-dialog="crypto_terms" data-what="crypto_terms">&nbsp;</a><br/><textarea name="plaintext" spellcheck="false" id="hash_calculator_plaintext" class="mini">dCode</textarea><br/>
                                                                                                                                                                                                                                      ^~~~~~~~~~                                  
 174 | <label class="nostar" id="label_hash_calculator_source_file" for="hash_calculator_source_file"><input type="radio" id="hash_calculator_source_file" name="source" value="file" > From a file</label><br/>
 175 | <label for="hash_calculator_file">File</label>
 176 |    <input type="file" id="hash_calculator_file" name="file" style="margin-left:1em;" />

[info] keyword match:
 176 |    <input type="file" id="hash_calculator_file" name="file" style="margin-left:1em;" />
 177 |    <span id="hash_calculator_file_span"><span id="hash_calculator_file_text">&nbsp;</span> <a href="javascript:;" id="hash_calculator_file_remove">✖</a></span>
 178 |    <input type="hidden" id="hash_calculator_file_file" name="file_file" value="" autocomplete="off" /><br/>
 179 > <button data-post="source,plaintext,file" post="source,plaintext,file">Encrypt</button>
                                  ^~~~~~~~~~                                                  
 180 | <div class="cf "><span>See also:</span> <a href="/md4-hash">MD4</a> — <a href="/sha1-hash">SHA-1</a> — <a href="/sha256-hash">SHA-256</a> — <a href="/sha512-hash">SHA-512</a></div>
 181 | </form>
 182 | <h2 class="h2_form" id="f2">MD5 Hash Search</h2>

[info] keyword match:
 176 |    <input type="file" id="hash_calculator_file" name="file" style="margin-left:1em;" />
 177 |    <span id="hash_calculator_file_span"><span id="hash_calculator_file_text">&nbsp;</span> <a href="javascript:;" id="hash_calculator_file_remove">✖</a></span>
 178 |    <input type="hidden" id="hash_calculator_file_file" name="file_file" value="" autocomplete="off" /><br/>
 179 > <button data-post="source,plaintext,file" post="source,plaintext,file">Encrypt</button>
                                                               ^~~~~~~~~~                     
 180 | <div class="cf "><span>See also:</span> <a href="/md4-hash">MD4</a> — <a href="/sha1-hash">SHA-1</a> — <a href="/sha256-hash">SHA-256</a> — <a href="/sha512-hash">SHA-512</a></div>
 181 | </form>
 182 | <h2 class="h2_form" id="f2">MD5 Hash Search</h2>

``````````

## STDERR

(empty)
