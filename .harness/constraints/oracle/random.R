# 基础 R 的可复现独立样本。第 2、3 列是用空格分隔的观测。
local({
  set.seed(20261223)
  options(digits=17)
  for (i in seq_len(24)) {
    n <- sample(6:21,1)
    x <- round(rnorm(n, 2, 1),3)
    y <- round(rnorm(n, 2.5, 1.4),3)
    for (name in c("welch","paired","pearson")) {
      b <- if (name=="welch") c(y,0.35) else y
      r <- if (name=="pearson") cor.test(x,b) else t.test(x,b,paired=name=="paired")
      stat <- if (name=="pearson") r$estimate else r$statistic
      cat(name,paste(x,collapse=" "),paste(b,collapse=" "),unname(stat),
          r$p.value,unname(r$parameter),r$conf.int[1],r$conf.int[2],sep=",")
      cat("\n")
    }
  }
})