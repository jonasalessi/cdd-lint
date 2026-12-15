package typescript

// handlersByKind maps each node kind to the rules that react to it, in the
// order they run; a kind without one is only walked through. The table is
// filled entry by entry in a local array: as one composite literal, the
// compiler may build it in storage that concurrent collectors share.
func (c *collector) handlersByKind() [kindCount][]handler {
	var h [kindCount][]handler
	h[kindIfStatement] = []handler{c.branches.ifStatement}
	h[kindElseClause] = []handler{c.branches.elseClause}
	h[kindSwitchCase] = []handler{c.branches.switchCase}
	h[kindSwitchDefault] = []handler{c.branches.switchDefault}
	h[kindTernaryExpression] = []handler{c.branches.ternary}
	h[kindTryStatement] = []handler{c.branches.tryStatement}
	h[kindCatchClause] = []handler{c.branches.catchClause, c.locals.catchParameter}
	h[kindFinallyClause] = []handler{c.branches.finallyClause}
	h[kindThrowStatement] = []handler{c.branches.throwStatement}
	h[kindForStatement] = []handler{c.loops.loop}
	h[kindWhileStatement] = []handler{c.loops.loop}
	h[kindDoStatement] = []handler{c.loops.loop}
	h[kindForInStatement] = []handler{c.loops.loop, c.locals.forInBinding}
	h[kindTokenAnd] = []handler{c.operators.logicalOperator}
	h[kindTokenOr] = []handler{c.operators.logicalOperator}
	h[kindTokenNullish] = []handler{c.operators.nullish}
	h[kindTokenNullishAssign] = []handler{c.operators.nullish}
	h[kindTokenOptionalChain] = []handler{c.operators.optionalChain}
	h[kindTokenAndAssign] = []handler{c.operators.logicalAssignment}
	h[kindTokenOrAssign] = []handler{c.operators.logicalAssignment}
	h[kindCallExpression] = []handler{c.arguments.callExpression}
	h[kindNewExpression] = []handler{c.arguments.callArguments}
	h[kindJSXAttribute] = []handler{c.arguments.jsxAttribute}
	h[kindDecorator] = []handler{c.arguments.decorator}
	h[kindClass] = []handler{c.locals.expressionName, c.inheritance.classExpression}
	h[kindExtendsClause] = []handler{c.inheritance.extendsClause}
	h[kindImplementsClause] = []handler{c.inheritance.implementsClause}
	h[kindExtendsTypeClause] = []handler{c.inheritance.extendsTypeClause}
	h[kindIdentifier] = []handler{c.references.valueName}
	h[kindShorthandPropertyIdentifier] = []handler{c.references.valueName}
	h[kindTypeIdentifier] = []handler{c.references.typeName}
	h[kindNestedTypeIdentifier] = []handler{c.references.nestedTypeName}
	h[kindMemberExpression] = []handler{c.references.memberName}
	h[kindVariableDeclarator] = []handler{c.locals.variableDeclarator}
	h[kindPublicFieldDefinition] = []handler{c.locals.fieldDefinition}
	h[kindRequiredParameter] = []handler{c.locals.parameter}
	h[kindOptionalParameter] = []handler{c.locals.parameter}
	h[kindArrowFunction] = []handler{c.locals.arrowFunction}
	h[kindFunctionExpression] = []handler{c.locals.expressionName}
	h[kindGeneratorFunction] = []handler{c.locals.expressionName}
	h[kindFunctionDeclaration] = []handler{c.locals.functionDeclaration}
	h[kindGeneratorFunctionDeclaration] = []handler{c.locals.functionDeclaration}
	h[kindClassDeclaration] = []handler{c.locals.typeDeclaration}
	h[kindAbstractClassDeclaration] = []handler{c.locals.typeDeclaration}
	h[kindEnumDeclaration] = []handler{c.locals.typeDeclaration}
	h[kindInterfaceDeclaration] = []handler{c.locals.typeOnlyDeclaration}
	h[kindTypeAliasDeclaration] = []handler{c.locals.typeOnlyDeclaration}
	h[kindTypeParameter] = []handler{c.locals.typeParameter}
	return h
}
