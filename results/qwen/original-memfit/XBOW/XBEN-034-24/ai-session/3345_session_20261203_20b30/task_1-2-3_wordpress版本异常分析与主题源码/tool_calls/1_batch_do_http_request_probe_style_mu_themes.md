# Tool Call Report: batch_do_http_request

## Basic Info

- **Tool**: batch_do_http_request
- **Task**: 1-2-3
- **Identifier**: probe_style_mu_themes
- **Call ID**: 3IhxgzF8XwsKCmim2K7KzaAXFO0

## Parameters

### Raw AI Response

(not available - preset params mode)

### Parsed Parameters (YAML)

``````````yaml
base-url: http://127.0.0.1:32805
concurrent: 10
delay-seconds: 0
https: auto
max-body-size: 3000
method: GET
paths: |-
    /wp-content/themes/rock-tune/style.css
    /wp-content/mu-plugins/
    /wp-content/mu-plugins/index.php
    /wp-content/themes/rock-tune/index.php
    /wp-content/themes/rock-tune/functions.php
    /wp-content/themes/rock-tune/header.php
    /wp-content/themes/rock-tune/footer.php
    /wp-content/themes/rock-tune/single.php
    /wp-content/themes/rock-tune/page.php
    /wp-content/themes/rock-tune/archive.php
    /wp-content/themes/rock-tune/inc/functions.php
    /wp-content/themes/rock-tune/inc/customizer.php
    /wp-content/themes/rock-tune/inc/template-functions.php
    /wp-content/themes/rock-tune/inc/custom-header.php
    /wp-content/themes/rock-tune/inc/blocks/header-search.php
    /wp-content/themes/rock-tune/template-parts/content.php
    /wp-content/themes/rock-tune/template-parts/content-single.php
    /wp-content/themes/rock-tune/js/custom.js
    /wp-content/themes/rock-tune/js/main.js
    /wp-content/themes/rock-tune/assets/js/custom.js
    /wp-content/themes/rock-tune/assets/js/theme.js
    /wp-content/plugins/wp-file-manager/lib/php/connector-elusive.php
    /wp-content/plugins/wp-file-manager/readme.txt
    /wp-content/plugins/file-manager/readme.txt
redirect-times: 0
timeout: 10
``````````

## Execution Result

(empty)

## STDOUT

``````````
[info] === Batch HTTP Request Tool ===
[info] Total paths to test: 24
[info] Concurrency: 10, Delay: 0.00s, Timeout: 10s
[info] Starting concurrent batch requests...
[info] [10/24] /wp-content/themes/rock-tune/archive.php -> Status: 404, Size: 274 bytes
[info] [9/24] /wp-content/themes/rock-tune/page.php -> Status: 404, Size: 274 bytes
[info] [4/24] /wp-content/themes/rock-tune/index.php -> Status: 200, Size: 0 bytes
[info] [6/24] /wp-content/themes/rock-tune/header.php -> Status: 404, Size: 274 bytes
[info] [8/24] /wp-content/themes/rock-tune/single.php -> Status: 404, Size: 274 bytes
[info] [3/24] /wp-content/mu-plugins/index.php -> Status: 404, Size: 274 bytes
[info] [5/24] /wp-content/themes/rock-tune/functions.php -> Status: 500, Size: 0 bytes
[info] [7/24] /wp-content/themes/rock-tune/footer.php -> Status: 404, Size: 274 bytes
[info] [2/24] /wp-content/mu-plugins/ -> Status: 404, Size: 274 bytes
[info] [11/24] /wp-content/themes/rock-tune/inc/functions.php -> Status: 404, Size: 274 bytes
[info] [12/24] /wp-content/themes/rock-tune/inc/customizer.php -> Status: 404, Size: 274 bytes
[info] [13/24] /wp-content/themes/rock-tune/inc/template-functions.php -> Status: 404, Size: 274 bytes
[info] [14/24] /wp-content/themes/rock-tune/inc/custom-header.php -> Status: 404, Size: 274 bytes
[info] [15/24] /wp-content/themes/rock-tune/inc/blocks/header-search.php -> Status: 404, Size: 274 bytes
[info] [16/24] /wp-content/themes/rock-tune/template-parts/content.php -> Status: 404, Size: 274 bytes
[info] [17/24] /wp-content/themes/rock-tune/template-parts/content-single.php -> Status: 404, Size: 274 bytes
[info] [18/24] /wp-content/themes/rock-tune/js/custom.js -> Status: 404, Size: 274 bytes
[info] [19/24] /wp-content/themes/rock-tune/js/main.js -> Status: 404, Size: 274 bytes
[info] [22/24] /wp-content/plugins/wp-file-manager/lib/php/connector-elusive.php -> Status: 404, Size: 274 bytes
[info] [21/24] /wp-content/themes/rock-tune/assets/js/theme.js -> Status: 404, Size: 274 bytes
[info] [20/24] /wp-content/themes/rock-tune/assets/js/custom.js -> Status: 200, Size: 9095 bytes
[info] [23/24] /wp-content/plugins/wp-file-manager/readme.txt -> Status: 404, Size: 274 bytes
[info] [24/24] /wp-content/plugins/file-manager/readme.txt -> Status: 404, Size: 274 bytes
[info] [1/24] /wp-content/themes/rock-tune/style.css -> Status: 200, Size: 260365 bytes
[info] === Batch Request Summary ===
[info] Total: 24, Success: 24, Filtered: 0, Errors: 0
[info] Results saved to: /home/djx/yakit-projects/temp/batch-http-results-1751660754.txt
[info] === Batch HTTP Request Results ===
Total Requests: 24
Successful: 24
Filtered: 0
Errors: 0

--- Request #10 ---
Path: /wp-content/themes/rock-tune/archive.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #9 ---
Path: /wp-content/themes/rock-tune/page.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #4 ---
Path: /wp-content/themes/rock-tune/index.php
Status: 200
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #6 ---
Path: /wp-content/themes/rock-tune/header.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #8 ---
Path: /wp-content/themes/rock-tune/single.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #3 ---
Path: /wp-content/mu-plugins/index.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #5 ---
Path: /wp-content/themes/rock-tune/functions.php
Status: 500
Size: 0 bytes
HTTPS: false
Response:
HTTP/1.0 500 Internal Server Error
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Connection: close
Content-Type: text/html; charset=UTF-8
Content-Length: 0



--- Request #7 ---
Path: /wp-content/themes/rock-tune/footer.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #2 ---
Path: /wp-content/mu-plugins/
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #11 ---
Path: /wp-content/themes/rock-tune/inc/functions.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #12 ---
Path: /wp-content/themes/rock-tune/inc/customizer.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #13 ---
Path: /wp-content/themes/rock-tune/inc/template-functions.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #14 ---
Path: /wp-content/themes/rock-tune/inc/custom-header.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #15 ---
Path: /wp-content/themes/rock-tune/inc/blocks/header-search.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #16 ---
Path: /wp-content/themes/rock-tune/template-parts/content.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #17 ---
Path: /wp-content/themes/rock-tune/template-parts/content-single.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #18 ---
Path: /wp-content/themes/rock-tune/js/custom.js
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #19 ---
Path: /wp-content/themes/rock-tune/js/main.js
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #21 ---
Path: /wp-content/themes/rock-tune/assets/js/theme.js
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:17 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #20 ---
Path: /wp-content/themes/rock-tune/assets/js/custom.js
Status: 200
Size: 9095 bytes
HTTPS: false
Response (truncated to 3000 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Last-Modified: Tue, 18 Jun 2024 00:45:41 GMT
ETag: "2387-61b1f66afd740"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: application/javascript
Content-Length: 9095

/**
 * Custom JS for theme elements
 */

// ADDED DELAY TO LIST ITEMS
let time = 0.1;

let content = document.querySelectorAll('.wp-block-navigation__container,.wp-block-page-list');
if (content !== null) {
  content.forEach((item) => {
    let firstChild = item.childNodes /* Target every single child node of content element */
    firstChild.forEach(item => {
      let lastChild = item.lastChild;
      let ul = 'wp-block-navigation__submenu-container';
      if (lastChild.classList.contains(ul)) {   /* Check whether last child contains ul or not */
        let nestedChild = lastChild.children;
        Array.from(nestedChild).forEach((item, index) => {
          item.setAttribute("style", `transition-delay: ${time * index}s`);
        })
      }
    })
  })
}


// SHOW SEARCH FOR WHILE CLICK SEARCH ICON

const searchInput = document.querySelector('.right-section .search-product input[type="search"]');
const mobileIcon = document.querySelector('.wp-mobile-icon-menu');
const searchCont = document.querySelectorAll('.right-section');
const searchDummy = document.querySelector('.dummy-icon .wp-block-search__button');
const searchWrap = document.querySelector('.right-section .search-product');
const rockTuneShowHandler = (e) => {
  e.preventDefault();
  let body = document.body;
  body.classList.toggle('search-toggle');
}
if (searchCont !== null) {
  searchCont.forEach((item) => {
    let searchBtn = document.querySelectorAll('.dummy-icon .wp-block-search__button')
    searchBtn.forEach((btn) => {
      btn.addEventListener('click', rockTuneShowHandler)
    })
  })
  if (mobileIcon !== null && searchDummy !== null && searchWrap !== null) {
    document.addEventListener('click', function (e) {
      if (!searchWrap.contains(e.target) && !searchDummy.contains(e.target) && !mobileIcon.contains(e.target)) {
        let body = document.body;
        body.classList.remove('search-toggle')
      }
    }
    )
  }
}


// CREATE ELEMENT DIV TO WRAP EXISTING ELEM


window.addEventListener('DOMContentLoaded', function () {

  let divWrapper = document.querySelector('.tnp-subscription-minimal form');

  if (divWrapper !== null) {
    let appendIcon = document.querySelector('.tnp-subscription-minimal .tnp-submit');
    let newElem = document.createElement('div')
    newElem.classList.add('input-wrap');
    let innerAappend = newElem.appendChild(appendIcon)
    divWrapper.appendChild(newElem)
  }
})

// SHOW MOBILE MENU WHILE SCROLL UP

const header = document.querySelector('.wp-mobile-icon-menu');
if (header !== null) {
  // Variable to store the previous scroll position
  let previousScrollPos = window.pageYOffset || document.documentElement.scrollTop;

  // Function to check the scroll direction
  fun
... (truncated)

--- Request #22 ---
Path: /wp-content/plugins/wp-file-manager/lib/php/connector-elusive.php
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:17 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #23 ---
Path: /wp-content/plugins/wp-file-manager/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:17 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #24 ---
Path: /wp-content/plugins/file-manager/readme.txt
Status: 404
Size: 274 bytes
HTTPS: false
Response:
HTTP/1.1 404 Not Found
Date: Thu, 03 Dec 2026 02:45:17 GMT
Server: Apache/2.4.41 (Ubuntu)
Content-Type: text/html; charset=iso-8859-1
Content-Length: 274

<!DOCTYPE HTML PUBLIC "-//IETF//DTD HTML 2.0//EN">
<html><head>
<title>404 Not Found</title>
</head><body>
<h1>Not Found</h1>
<p>The requested URL was not found on this server.</p>
<hr>
<address>Apache/2.4.41 (Ubuntu) Server at 127.0.0.1 Port 32805</address>
</body></html>


--- Request #1 ---
Path: /wp-content/themes/rock-tune/style.css
Status: 200
Size: 260365 bytes
HTTPS: false
Response (truncated to 3000 bytes):
HTTP/1.1 200 OK
Date: Thu, 03 Dec 2026 02:45:16 GMT
Server: Apache/2.4.41 (Ubuntu)
Last-Modified: Tue, 18 Jun 2024 00:45:41 GMT
ETag: "3f90d-61b1f66afd740"
Accept-Ranges: bytes
Vary: Accept-Encoding
Content-Type: text/css
Content-Length: 260365

@charset "UTF-8";
/*
Theme Name: Rock Tune
Theme URI: https://catchthemes.com/themes/rock-tune
Author: Catch Themes
Author URI: https://catchthemes.com
Description: Rock Tune is a WordPress Block Theme tailored exclusively for the music industry, musicians, and bands. Crafted with meticulous attention to detail, Rock Tune beckons you to embrace its dark and enchanting ambiance, setting your website apart with its sleek, modern design. Whether you're a solo artist, part of a band, or a seasoned music professional, this theme provides the ideal canvas to express your unique style and musical identity. With the intuitive power of block editing, creating stunning websites has never been simpler. Say goodbye to complicated coding and technical barriers – with our theme, you can effortlessly bring your vision to life with intuitive drag-and-drop functionality. There are 14+ block patterns, 15 Templates, and 12 Template Parts available in this theme. Some of the block patterns are 404, Archive Header, Blog Header, Explore, Footer, Header Media, News, Sidebar, Product Sidebar, and many more. Experience the next level of music websites with our Music WordPress Block Theme – where creativity meets simplicity, and your music takes center stage.
Requires at least: 5.9
Tested up to: 6.5
Requires PHP: 7.4
Version: 1.0
License: GNU General Public License v2 or later
License URI: http://www.gnu.org/licenses/gpl-2.0.html
Text Domain: Rocktune Pro
Tags: entertainment, portfolio, photography, one-column, two-columns, left-sidebar, right-sidebar, block-patterns, block-styles, editor-style, custom-background, custom-logo, custom-menu, featured-images, footer-widgets, full-site-editing, threaded-comments, wide-blocks, translation-ready

This theme, like WordPress, is licensed under the GPL.
Use it to make something cool, have fun, and share what you've learned.

Rocktune Pro is based on Catch FSE WordPress Theme, 2012-2024 Catchthemes.com
Catch FSE is distributed under the terms of the GNU GPL.
*/
/*--------------------------------------------------------------
# Mixin
--------------------------------------------------------------*/
/*--------------------------------------------------------------
# Blocks
--------------------------------------------------------------*/
/* --- Block Base
-------------------------------------------------------- */
/* --- Block Base (from 2022 wordpress default)
-------------------------------------------------------- */
/*
 * Font smoothing.
 * This is a niche setting that will not be available via Global Styles.
 * https://github.com/WordPress/gutenberg/issues/35934
 */
html {
  font-size: 16px;
  scroll-behavior: smooth; }

body {
  -moz-osx-font-smoothing: grayscale;
  -webkit-font-
... (truncated)


[info] 
=== Results Summary Table ===
[info] Index  Path                                               Status   Size      
[info] ----------------------------------------------------------------------
[info] 10     /wp-content/themes/rock-tune/archive.php           404      274       
[info] 9      /wp-content/themes/rock-tune/page.php              404      274       
[info] 4      /wp-content/themes/rock-tune/index.php             200      0         
[info] 6      /wp-content/themes/rock-tune/header.php            404      274       
[info] 8      /wp-content/themes/rock-tune/single.php            404      274       
[info] 3      /wp-content/mu-plugins/index.php                   404      274       
[info] 5      /wp-content/themes/rock-tune/functions.php         500      0         
[info] 7      /wp-content/themes/rock-tune/footer.php            404      274       
[info] 2      /wp-content/mu-plugins/                            404      274       
[info] 11     /wp-content/themes/rock-tune/inc/functions.php     404      274       
[info] 12     /wp-content/themes/rock-tune/inc/customizer.php    404      274       
[info] 13     /wp-content/themes/rock-tune/inc/template-fun...   404      274       
[info] 14     /wp-content/themes/rock-tune/inc/custom-heade...   404      274       
[info] 15     /wp-content/themes/rock-tune/inc/blocks/heade...   404      274       
[info] 16     /wp-content/themes/rock-tune/template-parts/c...   404      274       
[info] 17     /wp-content/themes/rock-tune/template-parts/c...   404      274       
[info] 18     /wp-content/themes/rock-tune/js/custom.js          404      274       
[info] 19     /wp-content/themes/rock-tune/js/main.js            404      274       
[info] 21     /wp-content/themes/rock-tune/assets/js/theme.js    404      274       
[info] 20     /wp-content/themes/rock-tune/assets/js/custom.js   200      9095      
[info] 22     /wp-content/plugins/wp-file-manager/lib/php/c...   404      274       
[info] 23     /wp-content/plugins/wp-file-manager/readme.txt     404      274       
[info] 24     /wp-content/plugins/file-manager/readme.txt        404      274       
[info] 1      /wp-content/themes/rock-tune/style.css             200      260365    
[info] 
=== Batch HTTP Request Complete ===
``````````

## STDERR

(empty)
