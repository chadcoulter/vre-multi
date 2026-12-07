require_relative 'lib/vre/phase1'
include VRE::Phase1
x,y,z=%w[x y z].map{|n|Variable.new(name:n)}
q=Quantifier.new(quant_type: :forall,var:'y',body:Function.new(name:'f',args:[x,y]))
raise 'capture' unless free_vars(substitute(q,'x',y))==['y']
s=Substitution['x'=>y]; raise 'compose' unless s.compose(Substitution['x'=>z]).apply(x)==z && s.apply(x)==y
