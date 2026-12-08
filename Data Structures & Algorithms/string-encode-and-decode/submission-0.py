class Solution:

    def __init__(self):
        self.h = set()

    def encode(self, strs: List[str]) -> str:
        print(strs)
        res = ""
        curr = 0
        for s in strs:
            res += s + "#"
            curr += len(s)
            self.h.add(curr)
            curr += 1
        return res

    def decode(self, s: str) -> List[str]:
        res = []
        curr = ''
        for i in range(len(s)):
            if i in self.h and s[i] == '#':
                res.append(curr)
                curr = ''
            else:
                curr += s[i]
        
        return res

