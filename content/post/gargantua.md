---
title: "Gargantua"
publishDate: ""
description: "What I learned from building a tar pit for naughty crawlers"
tags: ["software", "open web", "ai" ]
ogImage: "/blog-images/"
hidden: true
---

![cover photo holder](/blog-images/)

- Mixed feeling about AI, negative when seeing sites abused
- Went down rabbit hole of tarpits like Nepenthes
- Idea is crawlers should obey robots.txt; tarpit is a trap for disobedient actors
- Nepenthes was good, but did a bit more than what I was looking for, and it was written in Lua.
- I decided to write my own in Go as it has great network support
- I started backwards without looking at existing projects. The goal was to make a local web server, generate some babbler content, then serve it slowly and recursively.
- Started with Markov chain and Moby Dick as the text. Generates the text on start up and keeps in memory instead of re-generating for every request 
- General web server was pretty simple, came up with ways to use corpus text to get unique words. Add two paths for extra combos
- I started to wonder how efficient this would be due to the delay in response. I know I'm not burning through requests, so what are my limits?
- The more I dug the more I learned about how I was not bound by Ram or CPU, but file descriptor limits 
- <Insert FD Limit info>
- Result is the ability to hold hundreds of thousands of crawlers at once
- Minimal build and start up computation, runs on my raspberry pi
- Ability to fight back brute force with smarter options
