from photonic_vre.phase1 import *
x,y=Variable('x'),Variable('y')
body=Function('f',[x,y]); q=Quantifier(QuantifierType.FORALL,'y',body)
assert free_vars(substitute(q,'x',y))==['y']
assert Substitution({'x':y}).compose(Substitution({'x':Variable('z')})).apply(x)==Variable('z')
