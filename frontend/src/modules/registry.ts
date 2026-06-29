import { Base10BlocksModule } from './Base10Blocks'
import { FractionWallModule } from './FractionWall'
import { NumberLineModule } from './NumberLine'
import { ColumnMethodModule } from './ColumnMethod'
import { LongMultiplicationModule } from './LongMultiplication'
import { BODMASModule } from './BODMAS'
import { TimesTablesModule } from './TimesTables'
import { AnalogClockModule } from './AnalogClock'
import { ShapeMatrixModule } from './ShapeMatrix'
import { PerimeterAreaModule } from './PerimeterArea'
import { LiveGraphModule } from './LiveGraph'
import { PictogramModule } from './Pictogram'
import { FractionVisualizerModule } from './FractionVisualizer'
import { NumberBondsModule } from './NumberBonds'
import { LongDivisionModule } from './LongDivision'
import { ExplainMistakeModule } from './ExplainMistake'
import { RatioModuleModule } from './RatioModule'
import { QuestionProps } from '../types'
import { ComponentType } from 'react'

export const MODULE_REGISTRY: Record<string, ComponentType<QuestionProps>> = {
  Base10Blocks: Base10BlocksModule,
  FractionWall: FractionWallModule,
  NumberLineEstimator: NumberLineModule,
  ColumnMethod: ColumnMethodModule,
  LongMultiplication: LongMultiplicationModule,
  BODMASSequencer: BODMASModule,
  TimesTables: TimesTablesModule,
  AnalogClock: AnalogClockModule,
  ShapeMatrix: ShapeMatrixModule,
  PerimeterAreaGrid: PerimeterAreaModule,
  LiveGraphBuilder: LiveGraphModule,
  PictogramBuilder: PictogramModule,
  FractionVisualizer: FractionVisualizerModule,
  NumberBonds: NumberBondsModule,
  LongDivision: LongDivisionModule,
  ExplainMistake: ExplainMistakeModule,
  RatioModule: RatioModuleModule,
}

export function getModuleComponent(uiComponent: string): ComponentType<QuestionProps> | null {
  return MODULE_REGISTRY[uiComponent] ?? null
}
