//go:build go1.26

// Copyright 2026 The Cockroach Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or
// implied. See the License for the specific language governing
// permissions and limitations under the License.

package errors

import stderrors "errors"

// AsType finds the first error in err's tree that matches E.
// It delegates to [stderrors.AsType] and is available with Go 1.26 and later.
func AsType[E error](err error) (E, bool) { return stderrors.AsType[E](err) }
