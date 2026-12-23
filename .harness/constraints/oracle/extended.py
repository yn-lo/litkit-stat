import pandas as pd
import pingouin as pg
import statsmodels.api as sm
from statsmodels.stats.multitest import multipletests
from factor_analyzer.factor_analyzer import calculate_bartlett_sphericity
x=[1,2,2,3,3,4,4,5,5,6]
y=[2,1,3,2,4,4,3,5,4,6]
z=[1,2,3,2,4,3,5,4,6,5]
d=pd.DataFrame(dict(x=x,y=y,z=z))
print(pg.cronbach_alpha(d),calculate_bartlett_sphericity(d))
model=sm.OLS(y,sm.add_constant(d[['x','z']])).fit()
print(model.params,model.pvalues,model.conf_int())
for meth in ['holm','bonferroni','fdr_bh']:print(multipletests([.04,.01,.01,.5],method=meth)[1])