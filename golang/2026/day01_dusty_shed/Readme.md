<h2>--- Day 1: Dusty Shed ---</h2><p>&#34;So, you know how we&#39;ve been having such bad weather?&#34; The Elf&#39;s hat is almost blown off her head as she leads you further into the outskirts of the North Pole complex. &#34;The planes haven&#39;t been able to fly for a while, which means we&#39;re getting quite low on supplies. If we don&#39;t get new parts soon, we won&#39;t have time to make all the <em>presents for Christmas</em>!&#34;</p>
<p>She leads you around a corner and toward a building you&#39;ve never been inside. &#34;Of course, we haven&#39;t always used planes.&#34; You almost trip over a long piece of metal as she slowly pushes open a rusty door on the side of the building. It takes your vision a few moments to adjust to the darkness; at first, all you can make out is dust and cobwebs.</p>
<p>&#34;That brings us to our backup plan.&#34; You finally manage to resolve the large machine in the middle of the room: it&#39;s a giant Christmas train! Elves are hurriedly cleaning, organizing, loading, and otherwise preparing the train for immediate departure.</p>
<p>The Elf carefully leads you through the chaos. &#34;There&#39;s an old rail network that reaches enough of the important facilities near here to get us what we need, if you&#39;re quick.&#34; Clearly, the Elves have already decided that <em>you</em> will be going on this mission.</p>
<p>To save Christmas, the Elves need <em>you</em> to <em>return with the supplies they need by December 12th</em>.</p>
<p>Collect stars by solving puzzles.  Two puzzles will be made available on each day; the second puzzle is unlocked when you complete the first.  Each puzzle grants <em class="star">one star</em>. Good luck!</p>
<p>There are <em>only six more types of things</em> that the Elves need to find and load on the train before it can depart. All of the crates, tanks, boxes, and bins are labeled with the ID number of the type of thing they contain; the Elves have even found <em>a list of each container&#39;s ID number</em> (your puzzle input) for you to reference.</p>
<p>Unfortunately, although there was clearly a careful inventory management system at work here once, those records seem to have been lost, and so nobody remembers what each ID actually means.</p>
<p>You approach a group of Elves searching for the <em>contraptions, gizmos, and apparatuses</em>. They have had no luck searching through the hundreds of crates, but one of the Elves seems to recall that they used to have <em>a lot</em> of apparatuses and gizmos <em>and</em> contraptions.</p>
<p>Maybe there&#39;s a faster way to find what they&#39;re looking for: identify the <em>three most common</em> IDs in the list. For example:</p>
<pre><code>57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
</code></pre>
<p>In this list, the three most common IDs are <code><em>76</em></code>, <code><em>57</em></code>, and <code><em>43</em></code>. Surely, these are the IDs for the gizmos, contraptions, and apparatuses! (Multiplying these IDs together gives <code><em>186276</em></code>.)</p>
<p>Analyze your list of IDs. <em>What do you get if you multiply together the three IDs which appear most often?</em></p>
<h2 id="part2">--- Part Two ---</h2><p>That worked perfectly! The Elves quickly locate all the contraptions, apparatuses, and gizmos they need.</p>
<p>While they&#39;re loaded onto the train, you go to help the Elves looking for the remaining three types of things they need: <em>thingamabobs, thingamajigs, and screws</em>. One of the Elves vaguely recalls her grandfather complaining about how he had to walk <span title="Uphill! Both ways! It&#39;s a magic shed.">all the way across the shed</span> every time he needed a thingamajig, thingamabob, <em>or</em> a screw, since there were always so few containers of each.</p>
<p>This time, you&#39;ll need to identify the <em>three least common</em> IDs in the list. In the example list above, the three least common IDs are <code><em>45</em></code>, <code><em>78</em></code>, and <code><em>55</em></code>; these multiply together to produce <em><code>193050</code></em>.</p>
<p>Analyze your list of IDs again. <em>What do you get if you multiply together the three IDs which appear least often?</em></p>


```
=========
Problem #1
Result: 26547168
Time: 73.118µs
=========
Problem #2
Result: 44242704
Time: 61.867µs
=========
```