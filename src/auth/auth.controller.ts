import { Body, Controller, Post } from '@nestjs/common';
import { AuthService } from './auth.service';
import { SignUpDTO } from './dto/sign-up.dto';
import { SignInDTO } from './dto/sign-in.dto';

// TODO: Add Google & Apple Authorization
// TODO: Add /refresh endpoint to refresh access token
// TODO: Keep refresh token in the database with expiry date of 7 days. If the refresh token expired, make sure reauth
@Controller('auth')
export class AuthController {
  constructor(private readonly auth: AuthService) {}

  @Post('/signup')
  async signUp(@Body() dto: SignUpDTO) {
    return this.auth.signUp(dto);
  }

  @Post('/signin')
  async signIn(@Body() dto: SignInDTO) {
    return this.auth.signIn(dto);
  }
}
