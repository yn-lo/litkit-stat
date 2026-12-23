# 从仓库根目录运行。与 Go 固定回归用例共用人工输入。
options(digits=16)
d <- read.csv("examples/paired.csv", fileEncoding="UTF-8")
w <- reshape(d, idvar=c("id","arm"),timevar="visit",direction="wide")
delta <- w$score.干预后 - w$score.干预前
test <- t.test(delta[w$arm=="干预组"],delta[w$arm=="对照组"])
print(test$estimate)
print(c(test$statistic,test$p.value,test$parameter,test$conf.int))
for(method in c("holm","bonferroni","BH")) print(p.adjust(c(.04,.01,.01,.5),method))
x <- c(1,2,2,3,3,4,4,5,5,6)
y <- c(2,1,3,2,4,4,3,5,4,6)
z <- c(1,2,3,2,4,3,5,4,6,5)
m <- lm(y~x+z)
print(coef(summary(m)))
print(confint(m))
print(summary(m)$r.squared)
print(cor(cbind(x,y,z)))
# 原始量表 alpha 用独立 psych 包核对。
if (requireNamespace("psych", quietly=TRUE)) {
  print(psych::alpha(data.frame(x,y,z),check.keys=FALSE)$total)
  print(psych::cortest.bartlett(cor(cbind(x,y,z)),n=length(x)))
}