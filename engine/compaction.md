One hashtable (keydir) per segment file.
Writes only go to active segment file.
Reads go to the segment file indicated by the first hashtable where the key is present.
Compaction merges all old segment files into one, keeping only the live data.
When compaction completes, update the read keydir list and remove old stale files. 

Write -> File -> Keydir
Read -> Keydir -> File

Compaction process:

Scan N files 
Open a new file
Create a new keydir with fileId = largest fileId in the compaction list
Compact + merge$
Close the new file
Add the new file to LogReader
Add the new keydir to Index
Rename the new file to get the highest fileId from the retired ones
Retire old keydirs

$Compaction + merge  

Concurrently read N segment files
Compact each segment
Merge compacted segments
