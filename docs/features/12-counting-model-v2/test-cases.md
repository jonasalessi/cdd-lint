# Feature 12 — Counting model v2: Test Cases

Companion to [task.md](task.md). Every case is an acceptance test at the
CLI seam. A test writes a small project in `t.TempDir()`, runs
`cdd check --all --explain --format json` in-process, and asserts on the
JSON report: units, kinds, files, statuses, sides, item counts, occurrence
lines and the uncovered list. The expected counts are
counted by hand. Nothing is mocked. The helpers are in
`cmd/acceptance_helper_test.go`, and `cmd/acceptance_report_shape_test.go` is the
only place that knows the field names of the report.

The trailing comment of each test names the user stories (`US-n`) of the
spec that it covers. Run the suite with `go test ./cmd -run TestAcceptance`.

## FR-1 — Units

File: `cmd/acceptance_units_test.go`.

| Test | Stories |
| --- | --- |
| `TestAcceptanceFreeFunctionsShareOneUnit` | US-1 |
| `TestAcceptanceClassWithItsMethodsIsOneUnit` | US-2 |
| `TestAcceptanceNestedAndAnonymousTypesBillToTheOuterType` | US-3 |
| `TestAcceptanceTypeInsideAFreeFunctionBillsToOutsideTypes` | US-4 |
| `TestAcceptanceGoMethodsInAnotherFileJoinTheirType` | US-5, US-13 |
| `TestAcceptanceModuleLevelCodeIsMeasured` | US-6 |
| `TestAcceptanceKotlinExtensionFunctionIsOutsideTypes` | US-7 |
| `TestAcceptanceFileWithOnlyTypesHasNoOutsideUnit` | US-8 |
| `TestAcceptanceInterfacesAndAliasesAreUnits` | US-9 |
| `TestAcceptanceFileModeMakesOneUnitPerFile` | US-10 |
| `TestAcceptanceGoTestFileMethodStaysOnTheTestSide` | US-11 |
| `TestAcceptanceMembersInAnExcludedFileStayOut` | US-12 |
| `TestAcceptanceHomonymUnitsAreQualified` | US-14 |

## FR-2 — Narrowed runs and `cdd init` defaults (FR-6)

File: `cmd/acceptance_scope_test.go`.

| Test | Stories |
| --- | --- |
| `TestAcceptanceNarrowedRunCountsTheWholeUnit` | US-87, US-88 |
| `TestAcceptanceNarrowedRunMatchesTheFullRun` | US-87 |
| `TestAcceptanceNarrowedRunListsTheUncoveredConstructsOfItsUnitsOnly` | US-80, US-87 |
| `TestAcceptanceAgentHookSeesTheWholeUnit` | US-89 |
| `TestAcceptanceInitWritesTheTypeScriptTemplate` | US-72, US-75 |
| `TestAcceptanceInitWritesTheJavaGoAndKotlinTemplates` | US-72, US-73, US-74, US-59 |
| `TestAcceptanceInitConfigMeasuresItsOwnProject` | US-72 |

## FR-3 — Coupling

File: `cmd/acceptance_coupling_test.go`.

| Test | Stories |
| --- | --- |
| `TestAcceptanceCouplingCountsEachTypeOnce` | US-48, US-83 |
| `TestAcceptanceFunctionsAndConstantsAreNotCoupling` | US-49, US-55 |
| `TestAcceptanceSamePackageTypesAreCoupling` | US-50 |
| `TestAcceptanceJavaAndKotlinTypesAreCouplingToEachOther` | US-50 |
| `TestAcceptanceBarrelsAndPathAliasesResolve` | US-51 |
| `TestAcceptanceJavaInlineQualifiedNameIsCoupling` | US-52 |
| `TestAcceptanceEnumMemberAccessNamesTheType` | US-53 |
| `TestAcceptanceShadowedNamesAreNotTypes` | US-54 |
| `TestAcceptanceSameFileTypesDependOnTheUnitMode` | US-56 |
| `TestAcceptanceFrameworkTypesCostNothingUnlessConfigured` | US-57, US-58 |
| `TestAcceptanceUnresolvedInternalImportIsADoubt` | US-60 |

## FR-4 — Counting

### TypeScript (`cmd/acceptance_counting_ts_test.go`)

| Test | Stories |
| --- | --- |
| `TestAcceptanceIfElseCountsEachBranch` | US-15 |
| `TestAcceptanceTypeScriptStackedCasesAndDefaultCount` | US-17 |
| `TestAcceptanceTernaryIsItsOwnItemInsideJSX` | US-21 |
| `TestAcceptanceEveryLoopFormCountsAndIterationCallsDoNot` | US-22 |
| `TestAcceptanceNestedLoopAddsOneAndALambdaBreaksTheNesting` | US-23, US-24 |
| `TestAcceptanceLogicalOperatorsCountPerOperator` | US-25, US-26 |
| `TestAcceptanceLogicalAssignmentIsADoubt` | US-27, US-79 |
| `TestAcceptanceOptionalChainingIsItsOwnItem` | US-28 |
| `TestAcceptanceTryCatchFinallyCountsEachBlock` | US-30, US-31 |
| `TestAcceptanceFunctionArgumentsAtTheCallSite` | US-35, US-36, US-38, US-41 |
| `TestAcceptanceUnprovableFunctionNameIsADoubt` | US-37 |
| `TestAcceptanceJSXFunctionPropsDoNotCount` | US-40 |
| `TestAcceptanceFunctionArgumentsOnlyInProductionWhenScoped` | US-43, US-63 |
| `TestAcceptanceExtendsOfAProjectClassIsInheritanceAndCoupling` | US-44, US-47 |
| `TestAcceptanceCommentsAndStringsDoNotCountButSubstitutionsDo` | US-46 |
| `TestAcceptanceDecoratorsAreListedAsUncovered` | US-78 |

### Java and Kotlin (`cmd/acceptance_counting_jvm_test.go`)

| Test | Stories |
| --- | --- |
| `TestAcceptanceJavaCaseKeywordsCountAsWritten` | US-17, US-18 |
| `TestAcceptanceJavaNestedLoopAddsOne` | US-23 |
| `TestAcceptanceJavaMultiCatchAndResourcesCountAsBlocks` | US-30 |
| `TestAcceptanceJavaFunctionArgumentsAndAnonymousClasses` | US-35, US-45 |
| `TestAcceptanceJavaLogicalOperatorsCountPerOperator` | US-25, US-26 |
| `TestAcceptanceKotlinIfExpressionCountsAsBranches` | US-16 |
| `TestAcceptanceKotlinEveryWhenArmCounts` | US-20 |
| `TestAcceptanceKotlinSafeCallAndElvisAreOptionalChaining` | US-29 |
| `TestAcceptanceKotlinTrailingLambdaIsAFunctionArgument` | US-42 |
| `TestAcceptanceKotlinInheritanceNeedsAProjectClass` | US-44, US-45 |

### Go (`cmd/acceptance_counting_go_test.go`)

| Test | Stories |
| --- | --- |
| `TestAcceptanceGoEarlyReturnIsAnErrorCheck` | US-32 |
| `TestAcceptanceGoOtherErrorIfsAreBranches` | US-33 |
| `TestAcceptanceGoErrorCheckIsABranchWhenNotConfigured` | US-34 |
| `TestAcceptanceGoCaseKeywordsInSwitchesAndSelects` | US-19 |
| `TestAcceptanceGoGoAndDeferTargetsAreNotArguments` | US-39 |
| `TestAcceptanceGoEmbeddingIsUncoveredWithoutCoupling` | US-78 |
| `TestAcceptanceGoUnresolvedInternalImportIsADoubtThatCountsNothing` | US-74, US-78 |
| `TestAcceptanceGoPackageVarWithAFuncLiteralIsMeasured` | US-6 |

## FR-5 — Configuration

File: `cmd/acceptance_config_test.go`.

| Test | Stories |
| --- | --- |
| `TestAcceptancePointsAreIntegersPerItem` | US-61, US-82 |
| `TestAcceptanceZeroPointItemsStayInTheBreakdown` | US-62 |
| `TestAcceptanceTestsHaveTheirOwnLimit` | US-64, US-81 |
| `TestAcceptanceProductionLimitAppliesToTestsByDefault` | US-65 |
| `TestAcceptanceInvalidConfigsAreRejected` | US-66, US-67, US-71 |
| `TestAcceptanceVersionOneAsksForANewInit` | US-71 |
| `TestAcceptanceOneItemIsEnough` | US-68 |
| `TestAcceptanceExcludeWinsOverTests` | US-69 |
| `TestAcceptancePerPathOverridesPointsAndLimits` | US-70 |
| `TestAcceptanceNestedConfigIsIgnoredWithAWarning` | US-76 |

## FR-7 — Report

File: `cmd/acceptance_report_test.go`.

| Test | Stories |
| --- | --- |
| `TestAcceptanceUnitAtTheLimitIsAnObservation` | US-77, US-86 |
| `TestAcceptanceViolationBlocksTheRun` | US-86 |
| `TestAcceptanceUncoveredConstructsCountEveryUnit` | US-78, US-80 |
| `TestAcceptanceCoveredConstructsAreNotListed` | US-78 |
| `TestAcceptanceExplainNamesTheFileOfEachOccurrence` | US-83, US-84 |
| `TestAcceptanceConsoleListsViolationsThenAtLimitThenUncovered` | US-85 |
| `TestAcceptanceMarkdownAndXMLCarryTheNewFields` | US-84 |

## Cross-check goldens (`cmd/acceptance_crosscheck_test.go`)

One fixture project per language, counted by hand. A change in a count fails the test.

| Test | Language |
| --- | --- |
| `TestAcceptanceCrossCheckTypeScript` | TypeScript |
| `TestAcceptanceCrossCheckJava` | Java |
| `TestAcceptanceCrossCheckGo` | Go |
| `TestAcceptanceCrossCheckKotlin` | Kotlin |

## Project files, units and doubts (`cmd/acceptance_project_test.go`)

| Test | Stories |
| --- | --- |
| `TestAcceptanceBuildTagTwinsAreOneUnit` | US-6 |
| `TestAcceptanceAnExcludedFileIsStillPartOfTheProject` | US-50, US-87 |
| `TestAcceptanceAnExcludedTypeScriptFileFeedsCoupling` | US-50 |
| `TestAcceptanceAnExcludedFileWithASyntaxErrorIsSilent` | US-87 |
| `TestAcceptanceAGoPackageNamedBuildIsMeasured` | US-1 |
| `TestAcceptanceAJavaPackageNamedBuildIsMeasured` | US-1 |

## TypeScript fixes (`cmd/acceptance_typescript_fixes_test.go`)

| Test | Stories |
| --- | --- |
| `TestAcceptanceTypeScriptDoubtIsListedOnlyWhenItsItemIsConfigured` | US-78 |
| `TestAcceptanceTypeScriptFunctionArgumentDoubtIsNotListedOnTheTestSide` | US-43, US-78 |
| `TestAcceptanceTypeScriptLoopCoversNestedLoopsAndFunctionArgumentCoversPromiseCatch` | US-78 |
| `TestAcceptanceTypeScriptReexportsResolveToTheDeclaration` | US-51 |
| `TestAcceptanceTypeScriptPathsComeFromAnExtendedConfig` | US-51 |
| `TestAcceptanceTypeScriptPathsComeFromReferencedConfigs` | US-51 |
| `TestAcceptanceTypeScriptTypeOfADeclarationFileIsAProjectType` | US-51 |

## Go fixes (`cmd/acceptance_go_fixes_test.go`)

| Test | Stories |
| --- | --- |
| `TestAcceptanceGoUnprovenErrorCheckIsABranchAndADoubtWhenThePointsDiffer` | US-32, US-78 |
| `TestAcceptanceGoUnprovenErrorCheckIsNoDoubtWhenBothItemsGiveTheSamePoints` | US-32, US-78 |
| `TestAcceptanceGoNilCheckOnAPointerParameterIsABranchAndNoDoubt` | US-33 |
| `TestAcceptanceGoRecoverIsUncoveredAndDeferIsCovered` | US-39, US-78 |
| `TestAcceptanceGoProvenFunctionArgumentsCountAndFieldsRaiseNoDoubt` | US-39 |
| `TestAcceptanceGoImportBindsThePackageClauseNameOfAProjectPackage` | US-52 |
| `TestAcceptanceGoLoopInAFuncLiteralInsideALoopIsNotNestedButADoubt` | US-22 |

## Java and Kotlin fixes (`cmd/acceptance_jvm_fixes_test.go`)

| Test | Stories |
| --- | --- |
| `TestAcceptanceKotlinMemberImportAddsNoCouplingToItsOwner` | US-53 |
| `TestAcceptanceKotlinImportOfANestedTypeCouplesToItsTopLevelType` | US-53 |
| `TestAcceptanceOnDemandImportOfNestedTypesResolvesThroughTheTable` | US-53 |
| `TestAcceptanceJavaStaticImportOfANestedTypeNamesTheType` | US-53 |
| `TestAcceptanceKotlinBareSupertypeOfAProjectClassIsInheritance` | US-45 |
| `TestAcceptanceUnresolvedImportDoubtNeedsContextualCoupling` | US-74, US-78 |
| `TestAcceptanceLoopCoversNestedLoops` | US-78 |
| `TestAcceptanceKotlinTrailingLambdaAfterValueArgumentsIsCovered` | US-78 |
| `TestAcceptanceLoopAcrossALambdaIsANestedLoopDoubt` | US-22 |
| `TestAcceptanceKotlinOneLineInterfaceFileIsMeasured` | US-1 |
