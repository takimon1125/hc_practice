// `node:util`モジュールを、utilオブジェクトとしてインポートする
import * as util from "node:util";
import { getMounthOptionDate } from "./getMounthOptionDate.js";
import { createCalendarLog } from "./createCalendarLog.js";

// コマンドライン引数をparseArgs関数でパースする
const {
    values: {
        mounthOption
    }
} = util.parseArgs({
    options: {
        mounthOption: {
            type: 'string',
            short: 'm',
            default: ''
        }
    }
});

// カレンダーの日付を取得
const calendarDate = getMounthOptionDate(mounthOption);
//カレンダーを出力
createCalendarLog(calendarDate);
