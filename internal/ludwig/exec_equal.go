/**********************************************************************}
{                                                                      }
{            L      U   U   DDDD   W      W  IIIII   GGGG              }
{            L      U   U   D   D   W    W     I    G                  }
{            L      U   U   D   D   W ww W     I    G   GG             }
{            L      U   U   D   D    W  W      I    G    G             }
{            LLLLL   UUU    DDDD     W  W    IIIII   GGGG              }
{                                                                      }
{**********************************************************************/

// Name:         EXEC_EQUAL
//
// Description:  Commands that test the text and succeed or fail without changing it.

package ludwig

import "ludwig-go/internal/text"

func execEqualColumn(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		if j, _, err := TparToInt(&request, 1); err == nil {
			switch s.rept {
			case LeadParamNone, LeadParamPlus:
				s.cmdSuccess = (s.currentFrame.Dot.Col == j)
			case LeadParamMinus:
				s.cmdSuccess = (s.currentFrame.Dot.Col != j)
			case LeadParamPIndef:
				s.cmdSuccess = (s.currentFrame.Dot.Col >= j)
			case LeadParamNIndef:
				s.cmdSuccess = (s.currentFrame.Dot.Col <= j)
			}
		}
	}
}

func execEqualEol(s *execState) {
	switch s.rept {
	case LeadParamNone, LeadParamPlus:
		s.cmdSuccess = (s.currentFrame.Dot.Col == s.currentFrame.Dot.Line.Used+1)
	case LeadParamMinus:
		s.cmdSuccess = (s.currentFrame.Dot.Col != s.currentFrame.Dot.Line.Used+1)
	case LeadParamPIndef:
		s.cmdSuccess = (s.currentFrame.Dot.Col >= s.currentFrame.Dot.Line.Used+1)
	case LeadParamNIndef:
		s.cmdSuccess = (s.currentFrame.Dot.Col <= s.currentFrame.Dot.Line.Used+1)
	}
}

func execEqualEopEof(s *execState) {
	s.cmdSuccess = (s.currentFrame.Dot.Line.Next() == nil)
	if s.command == CmdEqualEof {
		if s.currentFrame.InputFile != 0 {
			if !s.currentFrame.InputFileObj().Eof {
				s.cmdSuccess = false
			}
		}
	}
	if s.rept == LeadParamMinus {
		s.cmdSuccess = !s.cmdSuccess
	}
}

func execEqualMark(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr != nil {
		s.returned = true
		return
	}
	var j int
	if j, s.cmdErr = TparToMark(&request); s.cmdErr != nil {
		s.returned = true
		return
	}
	if s.currentFrame.Marks[j] != nil {
		switch s.rept {
		case LeadParamNone, LeadParamPlus, LeadParamMinus:
			if s.currentFrame.Marks[j].Line == s.currentFrame.Dot.Line &&
				s.currentFrame.Marks[j].Col == s.currentFrame.Dot.Col {
				s.cmdSuccess = true
			}
			if s.rept == LeadParamMinus {
				s.cmdSuccess = !s.cmdSuccess
			}
		case LeadParamPIndef, LeadParamNIndef:
			if s.currentFrame.Marks[j].Line == s.currentFrame.Dot.Line {
				if s.rept == LeadParamPIndef {
					s.cmdSuccess = (s.currentFrame.Dot.Col >= s.currentFrame.Marks[j].Col)
				} else {
					s.cmdSuccess = (s.currentFrame.Dot.Col <= s.currentFrame.Marks[j].Col)
				}
			} else {
				lineNr := s.currentFrame.Dot.Line.Number()
				line2Nr := s.currentFrame.Marks[j].Line.Number()
				if s.rept == LeadParamPIndef {
					s.cmdSuccess = (lineNr >= line2Nr)
				} else {
					s.cmdSuccess = (lineNr <= line2Nr)
				}
			}
		}
	}
}

func execEqualString(s *execState) {
	var request text.TPar
	if s.cmdErr = TparGet1(s.currentFrame, s.tparam, s.command, &request); s.cmdErr == nil {
		if request.Len == 0 {
			// If didn't specify, use default
			request = s.currentFrame.EqsTpar
			if request.Len == 0 {
				Screen.Message(MsgNoDefaultStr)
				s.returned = true
				return
			}
		} else {
			s.currentFrame.EqsTpar = request // If did specify, save for next time
		}
	}
	s.cmdSuccess = EqsGetRepEqs(s.currentFrame, s.rept, request)
}
