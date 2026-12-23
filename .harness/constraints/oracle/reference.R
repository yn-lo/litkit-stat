# R 基础包即可运行。标准输出为 name,statistic,p 三列，无表头。
local({
  options(digits = 17)
  emit <- function(name, result) {
    cat(name, unname(result$statistic), result$p.value, sep = ",")
    cat("\n")
  }
  emit("shapiro", shapiro.test(c(2.72,7.39,20.09,54.6,148.4,403.4,1096.6,2981,8103,22026)))
  emit("ks", ks.test(seq(0,16,2), seq(9,25,2), exact = TRUE))
  emit("welch", t.test(c(-5,0,5,10,15), (-10:10)/10, var.equal = FALSE))
  emit("chi2", chisq.test(matrix(c(30,10,20,20), nrow = 2, byrow = TRUE), correct = FALSE))
  pearson <- cor.test(c(1,2,3,4), c(2,4,5,7))
  pearson$statistic <- pearson$estimate  # Result 报告 r，非 t
  emit("pearson", pearson)
  emit("kruskal", kruskal.test(list(c(1,2,3), c(4,5), c(6,7,8,9))))
})
