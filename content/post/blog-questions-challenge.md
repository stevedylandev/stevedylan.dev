---
title: "Blog Questions Challenge"
publishDate: "2026-12-21T00:55:03Z"
description: "Some background on my blog / personal website"
tags: ["blogging", "personal" ]
ogImage: "/blog-images/blog-preview.jpg"
hidden: false
---

![blog cover](/blog-images/blog-preview.jpg)

I recently saw [Olly](https://olly.world/blog-question-challenge) from [Pagecord](https://pagecord.com/) post about the [Blog Questions Challenge](https://kevquirk.com/blog-questions-challenge) that I have missed in previous years, but it seemed like a fun little post to write up as we go into the new year and I reflect on building this website over time!

## Why did you start blogging in the first place?

When I started to teach myself web development back in 2020, I thought it would be a good idea to document my progress and what I had learned each couple of weeks. It was pretty rough early on, but I can say I owe a lot to that decision as it helped me land a job in software. I tell every CS student they should start blogging their experience as soon as possible.

## What platform are you using to manage your blog and why did you choose it?

I'm currently using my own [custom Go framework](https://github.com/stevedylandev/stevedylan.dev) to do a combination of static and dynamic content. Pages like this one are compiled at build time, while others like [/now](/now) fetch data from other sources when they're visited. 

## Have you blogged on other platforms before?

Quite a few! When I first stated I was using some random dev blog site (might have been Dev to? I should look that up), then I switched to Medium for a while, and finally landed on using my own website + domain. I've also used [BearBlog](https://bearblog.dev) in the past for my smaller updates, but that's also been migrated to my own solutions.

## How do you write your posts? For example, in a local editing tool, or in a panel/dashboard that's part of your blog?

For my larger blog posts like this one I use Neovim on my laptop or my desktop. I SSH into the machine my website is hosted on, so writing a new post is just filling out a new markdown file and then running a single command to publish it. The smaller /now page updates I write in my own micro blogging platform called [posts](https://andromeda.build/apps/posts). 

## When do you feel most inspired to write?

Usually after I think about a topic long enough. Most of my blog posts are the result of stewing ideas for several weeks/months. If it doesn't hold my attention that long or doesn't seem like it would be interesting to read, I just let those ideas go. Inspiration often strikes when I'm either reading what someone else wrote, or listening to what someone else says.

## Do you publish immediately after writing, or do you let it simmer a bit as a draft?

Depends on the post, but generally I like to just send it. 

## What's your favourite post on your blog?

Hard to pick, but it would probably be [Indexing Standard.site](/posts/indexing-standard-site). While I don't necessarily prioritize atproto anymore, it was a really fun problem to solve and write about.

## Any future plans for your blog? Maybe a redesign, a move to another platform, or adding a new feature?

Well, I rewrote this site in Go today so that's probably enough for now lol. I'll always continue tweaking it and making it my own, and I will be self hosting it for the foreseeable future. 

---

Thanks if you've read this far! Would highly recommend checking out [this list](https://robertbirming.com/blog-question-replies/) of other blogs that have completed this challenge. If you end up writing your own, be sure to [let me know](mailto:contact@stevedylan.dev) so I can read it! 
