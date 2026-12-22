---
title: /about
---


My name is Steve and I'm an engineer with a passion for software that advances an open web and enables freedom. I'm currently working at [Stablecore](https://stablecore.com) as a senior solutions engineer. I'm also working on a host of other [projects](/projects), the latest being [Gargantua](https://gargantua.page). Check out what else I've been up to recently at my [now page](/now)!

<div class="flex justify-center not-prose">
  <img src="/img/pfp.png" alt="Profile picture of Steve Simkins" loading="eager" class="animate-fade-in"/>
</div>

Here's some more info about me:

- Currently at the foot of a mountain in Chattanooga TN.
- Married to the love of my life and we have two boys; they mean the world to me.
- I love spending time building side projects, but I also have a plethora of random hobbies. Some of which include birdwatching, collecting vinyls/cassettes, trying Chinese loose leaf tea, or doing amateur astronomy.
- I've worn many hats over the past decade, including archery technician, bank support specialist, and engineer.
- I have a killer waffle recipe handed down through my family. If you're lucky, maybe one day you'll get to try it.

Feel free to [reach out](mailto:contact@stevedylan.dev)!

## About this Site

This website began as a fork of the [Astro Cactus theme](https://astro.build/themes/details/astro-cactus/) with lots of my own customizations, but now stands as a custom Go binary that serves dynamic and static content.

<diagram src="/blog-images/personal-site-structure.svg" alt="multiple services connecting to stevedylan.dev" />

As illustrated above, I have multiple apps running outside my website that have APIs which let me fetch content from them and display it dynamically. Each request to one of these pages makes an API call to that service first and then renders the content in the sent HTML from the server (SSR). 

This architecture saves me the hassle from running everything from one massive app (ie my website) and lets me break up my services into atomic pieces. If you're interested to learn more about the small apps themselves, check them out [here](https://andromeda.build).

The site is hosted on my own hardware with a Cloudflare Tunnel, but I sleep well at night knowing I could easily move this to a VPS with little effort.

Everything you see is also MIT opened sourced and can be explored [here](https://github.com/stevedylandev/stevedylan.dev) or through `ssh git.stevedylan.dev -t stevedylan.dev`.

In regards to privacy, there is no tracking, cookies, analytics, or observability used on this site. If you visit my site, I have no idea that you did or who you are.
